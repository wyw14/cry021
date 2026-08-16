<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import EquipmentItemBoard from '../components/EquipmentItemBoard.vue'
import { useEquipmentItemsStore } from '../stores/equipmentItems'
const route = useRoute()
const equipmentItems = useEquipmentItemsStore()
onMounted(() => equipmentItems.search(String(route.params.id)))
</script>

<template><main><header><h1>灵感协作家庭空间</h1><el-input v-model="equipmentItems.query" placeholder="搜索标题、正文或标签" @keyup.enter="equipmentItems.search(String(route.params.id))"/></header><EquipmentItemBoard :equipmentItems="equipmentItems.items"/></main></template>
<style scoped>main { padding: 24px } header { display:flex; gap:24px; align-items:center; margin-bottom:24px } header .el-input { max-width: 520px }</style>
