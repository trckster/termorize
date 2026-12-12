<script setup lang="ts">
import { computed } from 'vue'
import { Download, Loader2 } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog'
import { useI18n } from '@/composables/useI18n'
import { androidUpdate as update, checkForUpdates, dismissUpdate, installUpdate, showUpdate } from '@/lib/android'

const { t } = useI18n()
const busy = computed(() => ['checking', 'downloading', 'permission'].includes(update.value?.status ?? ''))
function close() {
    if (!busy.value) dismissUpdate()
}

const description = computed(() => {
    switch (update.value?.status) {
        case 'available':
            return `Termorize ${update.value.version}`
        case 'checking':
            return t.value.androidChecking
        case 'downloading':
            return t.value.androidDownloading
        case 'permission':
            return t.value.androidPermission
        case 'denied':
            return t.value.androidDenied
        case 'invalid':
            return t.value.androidInvalid
        case 'failed':
            return t.value.androidFailed
        case 'unreachable':
            return t.value.androidUnavailable
        default:
            return t.value.androidCurrent
    }
})
</script>

<template>
    <Dialog v-if="update" :open="showUpdate" @update:open="close">
        <DialogContent class="max-w-sm" :hide-close="busy">
            <DialogHeader>
                <DialogTitle class="pr-8">
                    {{ update.status === 'available' ? t.androidAvailable : t.androidUpdates }}
                </DialogTitle>
                <DialogDescription role="status" class="flex items-center gap-2">
                    <Loader2 v-if="busy" class="size-4 shrink-0 motion-safe:animate-spin" />
                    {{ description }}
                </DialogDescription>
            </DialogHeader>
            <template v-if="update.status === 'available'">
                <p v-if="update.notes" class="whitespace-pre-line break-words text-sm leading-6">{{ update.notes }}</p>
                <p v-if="update.needsPermission" class="text-sm leading-5 text-muted-foreground">
                    {{ t.androidPermission }}
                </p>
            </template>
            <DialogFooter v-if="!busy">
                <Button variant="outline" class="min-h-12" @click="close">
                    {{ update.status === 'available' ? t.androidLater : t.close }}
                </Button>
                <Button v-if="update.status === 'available'" class="min-h-12" @click="installUpdate">
                    <Download /> {{ t.androidUpdateNow }}
                </Button>
                <Button v-else-if="update.status !== 'current'" class="min-h-12" @click="checkForUpdates">
                    {{ t.commonRetry }}
                </Button>
            </DialogFooter>
        </DialogContent>
    </Dialog>
</template>
