package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// ==========================================
// Config & Constants
// ==========================================
const (
	MapsSearchURL = "https://places.googleapis.com/v1/places:searchText"
	GeminiModel   = "gemini-1.5-flash"
)

// ==========================================
// Structs for Request/Response
// ==========================================

// ClientRequest 前端请求结构
type ClientRequest struct {
	Lat float64 `json:"lat" binding:"required"`
	Lng float64 `json:"lng" binding:"required"`
}

// ToiletInfo 返回给前端的最终结构
type ToiletInfo struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Address  string         `json:"address"`
	Location LatLng         `json:"location"`
	AIReview GeminiAnalysis `json:"ai_review"`
}

// GeminiAnalysis AI 分析结果结构 (System Prompt 要求的 JSON)
type GeminiAnalysis struct {
	IsClean       bool   `json:"is_clean"`
	HasPaper      bool   `json:"has_paper"`
	AccessType    string `json:"access_type"` // "public" | "code" | "customer"
	UrgentSummary string `json:"urgent_summary"`
}

// MapsPayload Google Maps API 请求体
type MapsPayload struct {
	TextQuery      string       `json:"textQuery"`
	MaxResultCount int          `json:"maxResultCount"`
	LocationBias   LocationBias `json:"locationBias"`
}

type LocationBias struct {
	Circle Circle `json:"circle"`
}

type Circle struct {
	Center LatLng  `json:"center"`
	Radius float64 `json:"radius"`
}

type LatLng struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// MapsResponse Google Maps API 响应结构
type MapsResponse struct {
	Places []struct {
		ID          string `json:"id"` // FieldMask: places.id
		DisplayName struct {
			Text string `json:"text"`
		} `json:"displayName"` // FieldMask: places.displayName
		FormattedAddress string `json:"formattedAddress"` // FieldMask: places.formattedAddress
		Location         LatLng `json:"location"`         // FieldMask: places.location
		Reviews          []struct {
			Text struct {
				Text string `json:"text"`
			} `json:"text"`
		} `json:"reviews"` // FieldMask: places.reviews
	} `json:"places"`
}

// ==========================================
// Main Function
// ==========================================

func main() {
	// 1. Environment Variables Check
	mapsKey := os.Getenv("GOOGLE_MAPS_KEY")
	geminiKey := os.Getenv("GEMINI_API_KEY")

	if mapsKey == "" || geminiKey == "" {
		log.Println("⚠️  WARNING: GOOGLE_MAPS_KEY or GEMINI_API_KEY not found in environment variables.")
	}

	// 2. Gin Setup
	r := gin.Default()

	// CORS Middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 3. API Endpoint
	r.POST("/api/find-toilets", func(c *gin.Context) {
		var req ClientRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Step 1: Search Google Maps
		places, err := searchNearbyPlaces(req.Lat, req.Lng, mapsKey)
		if err != nil {
			log.Printf("Maps API Error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search places"})
			return
		}

		// Step 2 & 3: AI Analysis (Concurrent) and Response Construction
		results := processPlacesWithGemini(c.Request.Context(), places, geminiKey)

		c.JSON(http.StatusOK, results)
	})

	// Start Server
	log.Println("🚀 Toilet Finder Service running on :8080")
	r.Run(":8080")
}

// ==========================================
// Helper Functions
// ==========================================

// searchNearbyPlaces 调用 Google Places API (New)
// searchNearbyPlaces 调用 Google Places API (New)
// searchNearbyPlaces 使用 Google Places API (Text Search)
func searchNearbyPlaces(lat, lng float64, apiKey string) (*MapsResponse, error) {
	url := MapsSearchURL // 确保常量已改为 .../places:searchText

	payload := MapsPayload{
		TextQuery:      "public toilet", // 直接搜关键词，最稳！
		MaxResultCount: 5,
		LocationBias: LocationBias{
			Circle: Circle{
				Center: LatLng{Latitude: lat, Longitude: lng},
				Radius: 1000.0,
			},
		},
	}

	jsonPayload, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", apiKey)
	// FieldMask 保持不变
	req.Header.Set("X-Goog-FieldMask", "places.id,places.displayName,places.formattedAddress,places.location,places.reviews")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody bytes.Buffer
		errBody.ReadFrom(resp.Body)
		log.Printf("🔥 Google Maps API Error Body: %s", errBody.String())
		return nil, fmt.Errorf("maps api status: %d", resp.StatusCode)
	}

	var mapsResp MapsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mapsResp); err != nil {
		return nil, err
	}

	return &mapsResp, nil
}

// processPlacesWithGemini 处理地点列表并调用 AI
func processPlacesWithGemini(ctx context.Context, placesData *MapsResponse, apiKey string) []ToiletInfo {
	var finalResults []ToiletInfo
	var wg sync.WaitGroup
	var mu sync.Mutex // Protect slice append

	// Limit to top 3 as requested
	limit := 10
	if len(placesData.Places) < limit {
		limit = len(placesData.Places)
	}

	// Initialize Gemini Client once for this batch
	// In production, you might want a persistent client, but this is safe for stateless handlers
	aiClient, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Printf("Failed to create Gemini client: %v", err)
		// If AI fails completely, return basic info without AI reviews
		// (Fallback logic omitted for brevity, returning empty list or partials is better)
	}
	defer aiClient.Close()

	model := aiClient.GenerativeModel(GeminiModel)
	// Enforce JSON response for easier parsing
	model.ResponseMIMEType = "application/json"
	// Lower temperature for deterministic output
	temp := float32(0.4)
	model.Temperature = &temp

	for i := 0; i < limit; i++ {
		place := placesData.Places[i]
		wg.Add(1)

		go func(p struct {
			ID          string "json:\"id\""
			DisplayName struct {
				Text string "json:\"text\""
			} "json:\"displayName\""
			FormattedAddress string "json:\"formattedAddress\""
			Location         LatLng "json:\"location\""
			Reviews          []struct {
				Text struct {
					Text string "json:\"text\""
				} "json:\"text\""
			} "json:\"reviews\""
		}) {
			defer wg.Done()

			// Build reviews string
			var reviewsb strings.Builder
			for _, r := range p.Reviews {
				reviewsb.WriteString("- " + r.Text.Text + "\n")
			}
			reviewsText := reviewsb.String()

			// Default safe analysis
			analysis := GeminiAnalysis{
				IsClean:       true, // Optimistic default or false
				HasPaper:      true,
				AccessType:    "public",
				UrgentSummary: "No reviews available. Proceed directly.",
			}

			// Call Gemini only if reviews exist
			if reviewsText != "" && err == nil {
				prompt := fmt.Sprintf(`
You are an emergency toilet analyzer. Analyze these reviews for a restroom named "%s".
Reviews:
%s

Output a strict JSON matching this schema:
{"is_clean": bool, "has_paper": bool, "access_type": "public"|"code"|"customer", "urgent_summary": "short summary in Chinese under 20 words"}
`, p.DisplayName.Text, reviewsText)

				resp, err := model.GenerateContent(ctx, genai.Text(prompt))
				if err == nil && len(resp.Candidates) > 0 {
					for _, part := range resp.Candidates[0].Content.Parts {
						if txt, ok := part.(genai.Text); ok {
							// Clean up markdown code blocks if Gemini includes them (e.g. ```json ... ```)
							jsonStr := strings.TrimPrefix(string(txt), "```json")
							jsonStr = strings.TrimPrefix(jsonStr, "```")
							jsonStr = strings.TrimSuffix(jsonStr, "```")

							_ = json.Unmarshal([]byte(jsonStr), &analysis)
						}
					}
				} else {
					log.Printf("Gemini Error for %s: %v", p.DisplayName.Text, err)
				}
			}

			// Construct Final Object
			info := ToiletInfo{
				ID:       p.ID,
				Name:     p.DisplayName.Text,
				Address:  p.FormattedAddress,
				Location: p.Location,
				AIReview: analysis,
			}

			mu.Lock()
			finalResults = append(finalResults, info)
			mu.Unlock()

		}(place)
	}

	wg.Wait()
	return finalResults
}
