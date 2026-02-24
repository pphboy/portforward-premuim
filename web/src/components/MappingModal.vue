<script setup lang="ts">
import { ref, watch } from 'vue'
import type { PortMapping } from '../types'

const props = defineProps<{
  mapping: PortMapping | null
}>()

const emit = defineEmits<{
  close: []
  save: [mapping: PortMapping]
}>()

const form = ref<PortMapping>({
  id: '',
  local_port: 8080,
  remote_host: 'localhost',
  remote_port: 80,
  enabled: true
})

const testing = ref(false)
const testResult = ref<'success' | 'failed' | null>(null)

watch(() => props.mapping, (newVal) => {
  if (newVal) {
    form.value = { ...newVal }
  } else {
    form.value = {
      id: crypto.randomUUID(),
      local_port: 8080,
      remote_host: 'localhost',
      remote_port: 80,
      enabled: true
    }
  }
}, { immediate: true })

function handleSubmit() {
  emit('save', { ...form.value })
}

async function testConnection() {
  testing.value = true
  testResult.value = null
  
  try {
    const controller = new AbortController()
    const timeoutId = setTimeout(() => controller.abort(), 3000)
    
    await fetch(`http://localhost:8081/api/test-connection`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ 
        host: form.value.remote_host, 
        port: form.value.remote_port 
      }),
      signal: controller.signal
    })
    clearTimeout(timeoutId)
    testResult.value = 'success'
  } catch {
    testResult.value = 'failed'
  } finally {
    testing.value = false
  }
}
</script>

<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-full items-center justify-center p-4">
      <div class="fixed inset-0 bg-black/30" @click="emit('close')"></div>
      
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-md p-6">
        <h2 class="text-xl font-semibold mb-6">
          {{ mapping ? 'Edit Mapping' : 'Add Mapping' }}
        </h2>

        <form @submit.prevent="handleSubmit" class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Local Port</label>
            <input
              v-model.number="form.local_port"
              type="number"
              min="1"
              max="65535"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-shadow"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Remote Host</label>
            <input
              v-model="form.remote_host"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-shadow"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Remote Port</label>
            <div class="flex gap-2">
              <input
                v-model.number="form.remote_port"
                type="number"
                min="1"
                max="65535"
                required
                class="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-shadow"
              />
              <button
                type="button"
                @click="testConnection"
                :disabled="testing"
                class="px-3 py-2 text-sm text-gray-600 border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50"
              >
                {{ testing ? 'Testing...' : 'Test' }}
              </button>
            </div>
            <p v-if="testResult === 'success'" class="mt-1 text-sm text-green-600">Connection successful!</p>
            <p v-else-if="testResult === 'failed'" class="mt-1 text-sm text-red-600">Connection failed</p>
          </div>

          <div class="flex items-center">
            <input
              v-model="form.enabled"
              type="checkbox"
              id="enabled"
              class="h-4 w-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
            />
            <label for="enabled" class="ml-2 text-sm text-gray-700">Enable immediately</label>
          </div>

          <div class="flex justify-end gap-3 mt-6">
            <button
              type="button"
              @click="emit('close')"
              class="px-4 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50"
            >
              Cancel
            </button>
            <button
              type="submit"
              class="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
            >
              {{ mapping ? 'Save' : 'Add' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
