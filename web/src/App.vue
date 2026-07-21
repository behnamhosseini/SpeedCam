<script setup lang="ts">
import { onMounted } from 'vue'
import MapView from './components/MapView.vue'
import SidePanel from './components/SidePanel.vue'
import { useSpeedStore } from './stores/speed'

const store = useSpeedStore()

onMounted(async () => {
  await store.init()
  store.connectSSE()
})
</script>

<template>
  <div class="appShell">
    <div class="leftPane">
      <MapView />
    </div>
    <aside class="rightPane">
      <SidePanel />
    </aside>
  </div>
</template>

<style scoped>
.appShell {
  height: 100vh;
  display: flex;
}
.leftPane {
  flex: 1 1 auto;
  min-width: 0;
}
.rightPane {
  width: 420px;
  border-left: 1px solid rgba(255, 255, 255, 0.12);
  padding: 12px;
  overflow: auto;
  background: rgba(0, 0, 0, 0.15);
}
</style>
