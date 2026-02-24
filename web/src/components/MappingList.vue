<script setup lang="ts">
import type { PortMapping } from '../types'

defineProps<{
  mappings: PortMapping[]
  loading: boolean
}>()

const emit = defineEmits<{
  edit: [mapping: PortMapping]
  delete: [id: string]
  refresh: []
}>()

function getStatusColor(enabled: boolean) {
  return enabled ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'
}
</script>

<template>
  <div class="bg-white rounded-xl shadow-sm overflow-hidden">
    <div v-if="loading" class="p-8 text-center text-gray-500">
      Loading...
    </div>
    
    <div v-else-if="mappings.length === 0" class="p-8 text-center text-gray-500">
      No port mappings configured. Click "Add Mapping" to create one.
    </div>

    <table v-else class="min-w-full divide-y divide-gray-200">
      <thead class="bg-gray-50">
        <tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Status</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Local Port</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Remote Host</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Remote Port</th>
          <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">Actions</th>
        </tr>
      </thead>
      <tbody class="bg-white divide-y divide-gray-200">
        <tr v-for="mapping in mappings" :key="mapping.id" class="hover:bg-gray-50">
          <td class="px-6 py-4 whitespace-nowrap">
            <span 
              class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full"
              :class="getStatusColor(mapping.enabled)"
            >
              {{ mapping.enabled ? 'Active' : 'Disabled' }}
            </span>
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
            :{{ mapping.local_port }}
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
            {{ mapping.remote_host }}
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
            :{{ mapping.remote_port }}
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
            <button
              @click="emit('edit', mapping)"
              class="text-blue-600 hover:text-blue-900 mr-4"
            >
              Edit
            </button>
            <button
              @click="emit('delete', mapping.id)"
              class="text-red-600 hover:text-red-900"
            >
              Delete
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
