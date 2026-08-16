<script setup lang="ts">
import type { EquipmentItem } from '../types'
defineProps<{ equipmentItems: EquipmentItem[] }>()
</script>

<template>
  <el-row :gutter="16">
    <el-col v-for="equipmentItem in equipmentItems" :key="equipmentItem.id" :span="8">
      <el-equipmentItem class="idea-equipmentItem">
        <template #header><strong>{{ equipmentItem.title }}</strong></template>
        <p>{{ equipmentItem.body }}</p>
        <el-tag>{{ equipmentItem.visibility }}</el-tag>
        <el-tag type="success">{{ equipmentItem.status }}</el-tag>
      </el-equipmentItem>
    </el-col>
  </el-row>
</template>

<style scoped>.idea-equipmentItem { margin-bottom: 16px; min-height: 180px }</style>
