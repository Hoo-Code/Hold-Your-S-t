<template>
  <div class="w-full h-64 rounded-xl overflow-hidden border border-gray-700 shadow-lg relative">
    <GoogleMap
      :api-key="apiKey"
      class="w-full h-full"
      :center="center"
      :zoom="15"
      :options="mapOptions"
    >
      <CustomMarker v-if="userLocation" :options="{ position: userLocation, anchorPoint: 'CENTER', zIndex: 999 }">
        <div class="relative flex flex-col items-center justify-center">
          <div class="absolute w-12 h-12 bg-red-500 rounded-full opacity-30 animate-ping"></div>
          <div class="relative z-10 text-3xl drop-shadow-md filter">😩</div>
          <div class="bg-black/50 text-white text-[10px] px-2 rounded-full mt-1 backdrop-blur-sm whitespace-nowrap">
            Me
          </div>
        </div>
      </CustomMarker>

      <CustomMarker 
        v-for="(toilet, index) in toilets" 
        :key="toilet.id" 
        :options="{ position: { lat: toilet.location.latitude, lng: toilet.location.longitude }, anchorPoint: 'CENTER', zIndex: 1 }"
      >
        <div 
          @click.stop="emit('open-map', toilet.location.latitude, toilet.location.longitude)"
          class="group flex flex-col items-center cursor-pointer hover:z-[100]">
           
           <div class="mb-1 bg-gray-800 border border-gray-600 text-white text-xs px-2 py-1 rounded shadow-lg flex flex-col items-center transition-transform duration-200 group-hover:scale-110">
             <span class="max-w-[100px] truncate font-bold">{{ toilet.name }}</span>
             
             <div class="absolute -bottom-1 w-2 h-2 bg-gray-800 border-b border-r border-gray-600 transform rotate-45"></div>
           </div>

           <div class="text-3xl animate-bounce-slow filter drop-shadow-md relative z-10 transition-transform duration-200 group-hover:-translate-y-1">
             🛖
           </div>
           
           </div>
      </CustomMarker>

    </GoogleMap>
    
    <div v-if="!userLocation" class="absolute inset-0 bg-gray-900/80 flex items-center justify-center z-10">
      <p class="text-gray-400 text-sm">Waiting for location...</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { GoogleMap, CustomMarker } from 'vue3-google-map'
import { computed } from 'vue'

const props = defineProps<{
  userLocation: { lat: number; lng: number } | null
  toilets: any[]
}>()

const emit = defineEmits<{
  (e: 'open-map', lat: number, lng: number): void
}>()

// 替换为你的 Key
const apiKey = import.meta.env.VITE_GOOGLE_MAPS_API_KEY 

const center = computed(() => {
  return props.userLocation || { lat: 22.5431, lng: 114.0579 }
})

const mapOptions = {
  disableDefaultUI: true,
  styles: [
    { elementType: "geometry", stylers: [{ color: "#242f3e" }] },
    { elementType: "labels.text.stroke", stylers: [{ color: "#242f3e" }] },
    { elementType: "labels.text.fill", stylers: [{ color: "#746855" }] },
    { featureType: "administrative.locality", elementType: "labels.text.fill", stylers: [{ color: "#d59563" }] },
    { featureType: "poi", elementType: "labels.text.fill", stylers: [{ color: "#d59563" }] },
    { featureType: "poi.park", elementType: "geometry", stylers: [{ color: "#263c3f" }] },
    { featureType: "poi.park", elementType: "labels.text.fill", stylers: [{ color: "#6b9a76" }] },
    { featureType: "road", elementType: "geometry", stylers: [{ color: "#38414e" }] },
    { featureType: "road", elementType: "geometry.stroke", stylers: [{ color: "#212a37" }] },
    { featureType: "road", elementType: "labels.text.fill", stylers: [{ color: "#9ca5b3" }] },
    { featureType: "road.highway", elementType: "geometry", stylers: [{ color: "#746855" }] },
    { featureType: "road.highway", elementType: "geometry.stroke", stylers: [{ color: "#1f2835" }] },
    { featureType: "road.highway", elementType: "labels.text.fill", stylers: [{ color: "#f3d19c" }] },
    { featureType: "transit", elementType: "geometry", stylers: [{ color: "#2f3948" }] },
    { featureType: "transit.station", elementType: "labels.text.fill", stylers: [{ color: "#d59563" }] },
    { featureType: "water", elementType: "geometry", stylers: [{ color: "#17263c" }] },
    { featureType: "water", elementType: "labels.text.fill", stylers: [{ color: "#515c6d" }] },
    { featureType: "water", elementType: "labels.text.stroke", stylers: [{ color: "#17263c" }] },
  ],
}
</script>

<style scoped>
.animate-bounce-slow {
  animation: bounce 2s infinite;
}

/* 解决地图 z-index 遮挡问题 */
.hover\:z-\[100\]:hover {
  z-index: 100;
}
</style>