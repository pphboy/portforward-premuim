import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { PortMapping } from '../types'

const API_BASE = 'http://localhost:8081/api'

export const useMappingStore = defineStore('mappings', () => {
  const mappings = ref<PortMapping[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function fetchMappings() {
    loading.value = true
    error.value = null
    try {
      const res = await fetch(`${API_BASE}/mappings`)
      const data = await res.json()
      mappings.value = data.mappings || []
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch mappings'
    } finally {
      loading.value = false
    }
  }

  async function addMapping(mapping: PortMapping) {
    loading.value = true
    error.value = null
    try {
      const res = await fetch(`${API_BASE}/mappings`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(mapping)
      })
      if (!res.ok) throw new Error('Failed to add mapping')
      await fetchMappings()
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to add mapping'
    } finally {
      loading.value = false
    }
  }

  async function updateMapping(mapping: PortMapping) {
    loading.value = true
    error.value = null
    try {
      const res = await fetch(`${API_BASE}/mappings/${mapping.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(mapping)
      })
      if (!res.ok) throw new Error('Failed to update mapping')
      await fetchMappings()
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to update mapping'
    } finally {
      loading.value = false
    }
  }

  async function deleteMapping(id: string) {
    loading.value = true
    error.value = null
    try {
      const res = await fetch(`${API_BASE}/mappings/${id}`, {
        method: 'DELETE'
      })
      if (!res.ok) throw new Error('Failed to delete mapping')
      await fetchMappings()
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to delete mapping'
    } finally {
      loading.value = false
    }
  }

  async function testConnection(host: string, port: number): Promise<boolean> {
    try {
      const controller = new AbortController()
      const timeoutId = setTimeout(() => controller.abort(), 3000)
      
      const res = await fetch(`${API_BASE}/test`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ host, port }),
        signal: controller.signal
      })
      clearTimeout(timeoutId)
      return res.ok
    } catch {
      return false
    }
  }

  return {
    mappings,
    loading,
    error,
    fetchMappings,
    addMapping,
    updateMapping,
    deleteMapping,
    testConnection
  }
})
