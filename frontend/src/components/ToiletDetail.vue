<script setup lang="ts">
import { ref, computed } from 'vue'
import { GoogleMap, CustomMarker } from 'vue3-google-map'

// 声明 google 全局变量，防止 TS 报错
declare const google: any

const props = defineProps<{
  userLocation: { lat: number; lng: number } | null
  toilet: any
}>()

const emit = defineEmits<{
  (e: 'go-back'): void,
  (e: 'open-map', lat: number, lng: number): void
}>()

const apiKey = import.meta.env.VITE_GOOGLE_MAPS_API_KEY // 记得替换你的 Key

const center = {
  lat: (props.userLocation!.lat + props.toilet.location.latitude) / 2,
  lng: (props.userLocation!.lng + props.toilet.location.longitude) / 2
}

const mapOptions = {
  disableDefaultUI: true,
  styles: [
    { elementType: "geometry", stylers: [{ color: "#242f3e" }] },
    { elementType: "labels.text.fill", stylers: [{ color: "#746855" }] },
    { featureType: "road", elementType: "geometry", stylers: [{ color: "#38414e" }] },
  ]
}

const showHelpModal = ref(false)
const showSupplyResults = ref(false)
const nearbyStores = ref<any[]>([])
const mapRef = ref<any>(null)

// 导航功能
const navigateToToilet = () => {
  const { latitude, longitude } = props.toilet.location
  emit("open-map", latitude, longitude);
}

// 紧急呼叫
const callEmergency = () => {
  let number = '112'
  const addr = props.toilet.address || ''
  if (/China|Shenzhen|Guangdong|CN/i.test(addr)) number = '120'
  else if (/USA|United States|US/i.test(addr)) number = '911'
  else if (/Japan|JP/i.test(addr)) number = '119'
  else if (/UK|United Kingdom|GB/i.test(addr)) number = '999'
  window.location.href = `tel:${number}`
}

// --- 核心修复：使用新版 Places API (New) ---
const searchSupplies = async () => {
  showSupplyResults.value = true
  nearbyStores.value = [] // 先清空，显示 Loading 状态
  
  try {
    // 1. 动态加载新版 Places 库 (这是 Google 推荐的新写法)
    const { Place } = await google.maps.importLibrary("places")
    const { LatLng } = await google.maps.importLibrary("core")

    const center = new LatLng(props.userLocation!.lat, props.userLocation!.lng)

    // 2. 发起新版“周边搜索”
    // 新版 API 使用“类型”而不是关键词，结果更准确
    const request = {
      fields: ['displayName', 'location', 'formattedAddress'], // 我们只需要名字和地址
      locationRestriction: {
        center: center,
        radius: 500, // 搜索半径 500米
      },
      // 指定搜索类型：便利店、超市、药店(drugstore)
      includedPrimaryTypes: ['convenience_store', 'supermarket', 'drugstore'],
      maxResultCount: 3, // 只取最近的3个
    }

    // 执行搜索
    const { places } = await Place.searchNearby(request)

    // 3. 处理结果
    if (places && places.length > 0) {
      nearbyStores.value = places.map((place: any) => ({
        name: place.displayName, // 新版 API 返回的是 displayName
        vicinity: place.formattedAddress // 新版用 formattedAddress 替代 vicinity
      }))
    } else {
      nearbyStores.value = [] // 没找到
    }

  } catch (error) {
    console.error("Places API Error:", error)
    // 如果报错，可能是在后台没开 Places API，或者 Billing 有问题
    nearbyStores.value = []
  }
}

// [新增] 组件内部的距离计算逻辑
const finalDistance = computed(() => {
  // 1. 如果后端本身就有返回距离，直接用后端的
  if (props.toilet.distance && props.toilet.distance > 0) {
    return props.toilet.distance
  }

  // 2. 如果后端没数据，但有坐标，我们自己算
  if (props.userLocation && props.toilet.location) {
    const lat1 = props.userLocation.lat
    const lng1 = props.userLocation.lng
    const lat2 = props.toilet.location.latitude
    const lng2 = props.toilet.location.longitude

    const R = 6371e3 // 地球半径
    const φ1 = lat1 * Math.PI / 180
    const φ2 = lat2 * Math.PI / 180
    const Δφ = (lat2 - lat1) * Math.PI / 180
    const Δλ = (lng2 - lng1) * Math.PI / 180

    const a = Math.sin(Δφ/2) * Math.sin(Δφ/2) +
              Math.cos(φ1) * Math.cos(φ2) *
              Math.sin(Δλ/2) * Math.sin(Δλ/2)
    const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1-a))

    return Math.round(R * c)
  }

  return 0 // 算不出来就显示 0
})
</script>

<template>
  <div class="flex flex-col h-full animate-slide-up pb-10">
    
    <div class="flex items-center mb-4">
      <button @click="emit('go-back')" class="bg-gray-800 p-2 rounded-full mr-4 hover:bg-gray-700 transition-colors">
        ⬅️ Back
      </button>
      <span class="font-bold text-lg truncate text-white">Toilet Details</span>
    </div>

    <div class="h-40 rounded-xl overflow-hidden mb-6 border border-gray-600 shadow-xl relative">
      <GoogleMap
        ref="mapRef"
        :api-key="apiKey"
        class="w-full h-full"
        :center="center"
        :zoom="15"
        :options="mapOptions"
      >
        <CustomMarker v-if="userLocation" :options="{ position: userLocation, anchorPoint: 'CENTER', zIndex: 2 }">
          <div class="text-2xl">😩</div>
        </CustomMarker>
        
        <CustomMarker :options="{ position: { lat: toilet.location.latitude, lng: toilet.location.longitude }, anchorPoint: 'CENTER', zIndex: 1 }">
           <div class="flex flex-col items-center">
             <div class="mb-1 bg-red-600 text-white text-[10px] px-1.5 py-0.5 rounded shadow animate-bounce">Goal</div>
             <div class="text-3xl filter drop-shadow-md">🛖</div>
           </div>
        </CustomMarker>
      </GoogleMap>
    </div>

    <div class="bg-gray-800 rounded-2xl p-5 border border-gray-700 shadow-2xl relative overflow-hidden">
      <div class="flex justify-between items-start">
        
        <div class="w-2/3 pr-2 space-y-3">
          <div>
            <h1 class="text-2xl font-black text-white leading-tight">{{ toilet.name }}</h1>
            <div class="flex items-center gap-2 mt-1">
              <span class="text-xs font-bold px-2 py-0.5 rounded bg-blue-600/30 text-blue-300 border border-blue-500/50">
                Public Toilet 🚾
              </span>
              <span class="text-xs text-gray-400">{{ finalDistance }}m away</span>
            </div>
          </div>

          <div class="text-sm text-gray-300">
            <span class="block text-gray-500 text-xs uppercase font-bold mb-0.5">Address</span>
            {{ toilet.address }}
          </div>
          
          <div class="text-sm text-gray-300">
             <span class="block text-gray-500 text-xs uppercase font-bold mb-0.5">Contact</span>
             {{ toilet.phone || 'N/A' }} 📞
          </div>

          <div class="flex flex-wrap gap-2 pt-1">
            <div class="flex items-center gap-1 bg-gray-900 px-2 py-1 rounded border border-gray-700">
              <span class="text-xs text-gray-400">Clean:</span>
              <span v-if="toilet.ai_review?.is_clean" class="text-yellow-400 text-xs">⭐⭐⭐⭐</span>
              <span v-else class="text-gray-500 text-xs">⭐⭐</span>
            </div>
            <div class="flex items-center gap-1 bg-gray-900 px-2 py-1 rounded border border-gray-700">
              <span class="text-xs text-gray-400">Paper:</span>
              <span v-if="toilet.ai_review?.has_paper" class="text-green-400 font-bold text-xs">✓ Yes</span>
              <span v-else class="text-red-400 font-bold text-xs">✕ No</span>
            </div>
          </div>
        </div>

        <div class="w-1/3 flex flex-col items-center">
          <button 
            @click="showHelpModal = true"
            class="w-full aspect-[3/4] bg-red-500/10 border-2 border-red-500 rounded-xl flex flex-col items-center justify-center gap-2 text-red-500 hover:bg-red-500 hover:text-white transition-all active:scale-95 shadow-[0_0_20px_rgba(239,68,68,0.2)]"
          >
            <span class="text-sm font-bold font-mono text-center leading-tight">Need<br>Help</span>
            <span class="text-3xl animate-pulse">🚨</span>
          </button>
          
          <button @click="navigateToToilet" class="mt-3 w-full py-2 bg-green-600 text-[10px] font-bold rounded-lg hover:bg-green-500 text-center text-white">
            NAVIGATE ↗
          </button>
        </div>
      </div>
    </div>

    <div class="mt-6">
      <h3 class="text-gray-400 text-sm font-bold uppercase mb-3">Reviews</h3>
      <div class="bg-gray-800/50 p-6 rounded-xl text-center border border-dashed border-gray-700">
        <p class="text-gray-500 italic text-sm">No reviews yet.</p>
      </div>
    </div>

    <div v-if="showHelpModal" class="fixed inset-0 z-[2000] bg-black/80 backdrop-blur-sm flex items-center justify-center p-6 animate-fade-in">
      <div class="bg-gray-800 w-full max-w-sm rounded-2xl border border-red-500/50 shadow-2xl overflow-hidden flex flex-col max-h-[80vh]">
        
        <div class="bg-red-900/30 p-4 border-b border-red-900/50 flex justify-between items-center">
          <h2 class="text-xl font-black text-red-400 uppercase tracking-widest">Emergency</h2>
          <button @click="showHelpModal = false" class="text-gray-400 hover:text-white">✕</button>
        </div>

        <div class="p-6 space-y-4 overflow-y-auto">
          <div v-if="!showSupplyResults">
            <button @click="searchSupplies" class="w-full py-4 bg-gray-700 hover:bg-gray-600 rounded-xl flex items-center px-4 gap-4 transition-colors group">
              <span class="text-4xl group-hover:scale-110 transition-transform">🧻</span>
              <div class="text-left">
                <div class="font-bold text-white">Need Supplies?</div>
                <div class="text-xs text-gray-400">Find paper/pads nearby</div>
              </div>
            </button>
          </div>
          
          <div v-else class="space-y-3">
             <div class="flex justify-between items-center mb-2">
               <span class="text-sm text-gray-400">Nearby Stores:</span>
               <button @click="showSupplyResults = false" class="text-xs text-blue-400">Back</button>
             </div>
             <div v-if="nearbyStores.length === 0" class="text-center py-4 text-gray-500 text-sm">Searching...</div>
             <div v-for="(store, idx) in nearbyStores" :key="idx" class="bg-gray-700 p-3 rounded-lg">
               <div class="font-bold text-white text-sm">{{ store.name }}</div>
               <div class="text-xs text-gray-400 truncate">{{ store.vicinity }}</div>
               <a :href="`https://www.google.com/search?q=${store.name}+phone`" target="_blank" class="block mt-2 bg-gray-600 text-center py-1 rounded text-xs hover:bg-gray-500 text-white">Find Number</a>
             </div>
          </div>

          <button @click="callEmergency" class="w-full py-4 bg-red-900/40 hover:bg-red-900/60 border border-red-900 rounded-xl flex items-center px-4 gap-4 transition-colors group">
            <span class="text-4xl group-hover:scale-110 transition-transform">🚑</span>
            <div class="text-left">
              <div class="font-bold text-red-300">Medical Help</div>
              <div class="text-xs text-red-400/70">Call ambulance</div>
            </div>
          </button>
        </div>
      </div>
    </div>

  </div>
</template>

<style scoped>
.animate-slide-up {
  animation: slideUp 0.4s cubic-bezier(0.16, 1, 0.3, 1);
}
.animate-fade-in {
  animation: fadeIn 0.3s ease-out;
}
@keyframes slideUp {
  from { transform: translateY(20px); opacity: 0; }
  to { transform: translateY(0); opacity: 1; }
}
@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}
</style>