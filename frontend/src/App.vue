<script setup lang="ts">
import { ref } from 'vue'
import ToiletMap from './components/ToiletMap.vue'
import ToiletDetail from './components/ToiletDetail.vue'

// Define State
const status = ref<'idle' | 'finding' | 'done'>('idle')
const toilets = ref<any[]>([])
const errorMsg = ref('')

// 用于存储用户当前位置
const userCoords = ref<{ lat: number; lng: number } | null>(null)

// 用于存储当前选中的厕所
const selectedToilet = ref<any>(null)

// Core Function: Find Toilets
const findToilets = () => {
  status.value = 'finding'
  errorMsg.value = ''
  toilets.value = []

  // 每次重新开始寻找时，确保清除选中状态
  selectedToilet.value = null

  // 1. Get Geolocation
  if (!navigator.geolocation) {
    errorMsg.value = "Your browser does not support Geolocation."
    status.value = 'idle'
    return
  }

  navigator.geolocation.getCurrentPosition(async (position) => {
    try {
      userCoords.value = {
        lat: position.coords.latitude,
        lng: position.coords.longitude
      }

      // 2. Send request to Go Backend
      const res = await fetch('/api/find-toilets', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          lat: position.coords.latitude,
          lng: position.coords.longitude
        })
      })

      if (!res.ok) throw new Error('Backend connection failed')
      
      const data = await res.json()
      toilets.value = data || []
      status.value = 'done'

    } catch (e) {
      console.error(e)
      errorMsg.value = "Search failed! Is the backend running? (go run main.go)"
      status.value = 'idle'
    }
  }, (err) => {
    errorMsg.value = "Location access denied. Please enable permissions!"
    status.value = 'idle'
  })
}

// Open Navigation
const openMap = (lat: number, lng: number) => {
  // api=1: General mode
  // destination: Target coordinates
  // dir_action=navigate: Try to launch navigation directly
  window.open(`https://www.google.com/maps/dir/?api=1&destination=${lat},${lng}`, '_blank')
}

// 点击列表项进入详情
const showDetail = (toilet: any) => {
  selectedToilet.value = toilet
}

// 从详情页返回列表
const closeDetail = () => {
  selectedToilet.value = null
}

// 计算距离的
const calculateDistance = (lat1: number, lng1: number, lat2: number, lng2: number) => {
  const R = 6371; // 地球半径 (km)
  const dLat = (lat2 - lat1) * Math.PI / 180;
  const dLng = (lng2 - lng1) * Math.PI / 180;
  const a = 
    Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(lat1 * Math.PI / 180) * Math.cos(lat2 * Math.PI / 180) * Math.sin(dLng / 2) * Math.sin(dLng / 2);
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
  const d = R * c;
  return Math.round(d * 1000); // 转换为米并取整
}
</script>

<template>
  <div class="min-h-screen bg-gray-900 text-white flex flex-col items-center justify-center p-4 overflow-hidden">
    
    <div v-if="status === 'idle'" class="text-center">
      <button 
        @click="findToilets"
        class="w-64 h-64 rounded-full bg-red-600 border-4 border-red-500 shadow-[0_0_50px_rgba(220,38,38,0.7)] flex flex-col items-center justify-center animate-pulse hover:scale-105 transition-transform active:scale-95"
      >
        <span class="text-6xl mb-2">🚨</span>
        <span class="text-2xl font-black uppercase tracking-widest">I Can't<br>Hold It</span>
      </button>
      <p v-if="errorMsg" class="mt-8 text-red-400 font-bold bg-red-900/30 p-2 rounded">{{ errorMsg }}</p>
    </div>

    <div v-else-if="status === 'finding'" class="text-center w-full">
      
      <div class="animation-stage relative w-80 h-48 mx-auto mb-8 select-none">
        
        <div class="hand-wrapper absolute left-6 bottom-0 z-30">
          <div class="text-6xl animate-toss origin-bottom-left">
            🫳
          </div>
        </div>

        <div class="projectile-x-wrapper absolute left-[60px] bottom-10 z-20 pointer-events-none">
          <div class="projectile-y-wrapper">
             <div class="text-4xl animate-spin-projectile">💩</div>
          </div>
        </div>

        <div class="toilet-wrapper absolute right-2 bottom-0 z-10">
          <div class="text-6xl animate-toilet-catch">
            🚽
          </div>
        </div>

        <svg class="absolute inset-0 w-full h-full pointer-events-none opacity-20" overflow="visible">
          <path d="M 60 140 Q 160 -30 260 150" fill="none" stroke="currentColor" stroke-width="2" stroke-dasharray="6,6" class="text-yellow-500"/>
        </svg>
      </div>

      <h2 class="text-2xl font-bold text-yellow-400 animate-pulse tracking-wider">
        PRECISION DELIVERY...
      </h2>
      <p class="text-gray-400 text-sm mt-3 font-mono">
        Searching for the nearest sanctuary...
      </p>
    </div>

    <div v-else-if="status === 'done'" class="w-full max-w-md space-y-4">
      <div v-if="selectedToilet" class="h-full">
        <ToiletDetail 
          :user-location="userCoords" 
          :toilet="selectedToilet"
          @go-back="closeDetail"
          @open-map="openMap"
        />
      </div>

      <div v-else class="space-y-4 animate-fade-in">
        <div class="flex justify-between items-center mb-6">
          <h2 class="text-xl font-bold text-green-400">Found {{ toilets.length }} Restrooms</h2>
          <button @click="status = 'idle'" class="text-sm text-gray-400 underline hover:text-white">Reset</button>
        </div>
  
        <div class="mb-6">
          <ToiletMap :user-location="userCoords" :toilets="toilets" @open-map="openMap" />
        </div>
  
        <div v-if="toilets.length === 0" class="text-center py-10 bg-gray-800 rounded-xl">
          <p class="text-gray-400">No public restrooms found nearby 😱</p>
        </div>
  
        <div 
          v-for="toilet in toilets" 
          :key="toilet.id"
          @click="showDetail(toilet)"
          class="bg-gray-800 p-4 rounded-xl border border-gray-700 hover:border-green-500 cursor-pointer transition-colors active:bg-gray-700 group"
        >
          <div class="flex justify-between items-start">
            <h3 class="font-bold text-lg text-white truncate w-2/3 group-hover:text-green-400 transition-colors">{{ toilet.name }}</h3>
            <span class="text-yellow-400 font-mono font-bold">
              {{ 
                toilet.distance || 
                (userCoords ? calculateDistance(userCoords.lat, userCoords.lng, toilet.location.latitude, toilet.location.longitude) : '???') 
              }}m</span>
          </div>
          <p class="text-gray-400 text-sm mt-1 truncate">{{ toilet.address }}</p>
          
          <div class="mt-3 pt-3 border-t border-gray-700 flex flex-wrap gap-2 text-xs">
            <span :class="toilet.ai_review?.is_clean ? 'bg-green-900 text-green-300' : 'bg-red-900 text-red-300'" class="px-2 py-1 rounded border border-white/10">
              {{ toilet.ai_review?.is_clean ? '✨ Clean' : '⚠️ Dirty' }}
            </span>
            <span :class="toilet.ai_review?.has_paper ? 'bg-blue-900 text-blue-300' : 'bg-yellow-900 text-yellow-300'" class="px-2 py-1 rounded border border-white/10">
              {{ toilet.ai_review?.has_paper ? '🧻 Paper' : '🚫 No Paper' }}
            </span>
            <span v-if="toilet.ai_review?.access_type === 'code'" class="bg-purple-900 text-purple-300 px-2 py-1 rounded border border-white/10">
              🔐 Code Req.
            </span>
            <p class="w-full mt-2 text-gray-300 italic">"{{ toilet.ai_review?.urgent_summary }}"</p>
          </div>
        </div>
      </div>
    </div>

  </div>
</template>

<style scoped>
/* 动画调整说明：
   由于手和厕所都向中间靠拢了，X轴的飞行总距离需要缩短，
   否则便便会飞过马桶。
*/

.animate-toss {
  animation: tossHand 1.5s linear infinite;
}

@keyframes tossHand {
  0% { transform: rotate(-45deg) translateX(-5px); }
  15% { transform: rotate(-60deg) translateX(-10px); } 
  25% { transform: rotate(10deg) translateX(5px) translateY(-5px); } 
  40% { transform: rotate(-45deg); } 
  100% { transform: rotate(-45deg); } 
}

/* --- X轴位移修正 --- */
.projectile-x-wrapper {
  animation: flyX 1.5s linear infinite;
}

@keyframes flyX {
  0% { transform: translateX(0); opacity: 0; }
  24% { opacity: 0; }
  25% { transform: translateX(0); opacity: 1; }
  
  /* 修正点：translateX(200px)
     起点 60px + 位移 200px = 终点 260px
     这正好对应 CSS 中马桶的中心位置 (320px容器 - 右边距24px - 半个身位)
  */
  85% { transform: translateX(200px); opacity: 1; }
  
  90% { opacity: 0; }
  100% { transform: translateX(200px); opacity: 0; }
}

/* --- Y轴 (保持不变) --- */
.projectile-y-wrapper {
  animation: flyY 1.5s infinite; 
}

@keyframes flyY {
  0%, 25% {
    transform: translateY(0) scale(0.5);
    animation-timing-function: cubic-bezier(0.33, 1, 0.68, 1);
  }
  55% {
    /* 顶点高度微调，配合变窄的拱形 */
    transform: translateY(-150px) scale(1.1); 
    animation-timing-function: cubic-bezier(0.32, 0, 0.67, 0);
  }
  85% {
    transform: translateY(20px) scale(0.4);
  }
  100% {
    transform: translateY(20px) scale(0.4);
  }
}

.animate-spin-projectile {
  animation: spinPoo 1.5s linear infinite;
}

@keyframes spinPoo {
  0%, 25% { transform: rotate(0deg); }
  85% { transform: rotate(720deg); }
  100% { transform: rotate(720deg); }
}

.animate-toilet-catch {
  animation: toiletBounce 1.5s ease-in-out infinite;
}

@keyframes toiletBounce {
  0%, 80% { transform: scale(1); }
  85% { transform: scale(1.15) translateY(5px); }
  90% { transform: scale(0.95); }
  100% { transform: scale(1); }
}
</style>