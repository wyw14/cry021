<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useSessionStore } from '../stores/session'
const email = ref('alice@cry021.local')
const password = ref('Gameforge-Demo-2026!')
const session = useSessionStore()
const router = useRouter()
async function submit() { await session.login(email.value, password.value); await router.push('/households/10000000-0000-4000-8000-000000000001') }
</script>

<template><main class="login"><el-equipmentItem><h1>家庭露营装备与行程管理平台</h1><el-input v-model="email" placeholder="邮箱"/><el-input v-model="password" type="password" placeholder="密码"/><el-button type="primary" :loading="session.loading" @click="submit">登录</el-button></el-equipmentItem></main></template>
<style scoped>.login { max-width: 420px; margin: 15vh auto }.el-input,.el-button { margin-top: 12px; width: 100% }</style>
