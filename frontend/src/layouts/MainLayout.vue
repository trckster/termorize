<template>
    <Header />
    <div class="pb-safe-nav">
        <router-view />
    </div>
    <BottomNav />
    <InstallHint />
</template>

<script setup lang="ts">
import Header from '@/components/Header.vue'
import InstallHint from '@/components/InstallHint.vue'
import BottomNav from '@/components/BottomNav.vue'
</script>
