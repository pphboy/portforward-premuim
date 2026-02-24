<script setup lang="ts">
import { onMounted } from 'vue'
import { useMappingStore } from './stores/mapping'
import MappingList from './components/MappingList.vue'
import MappingModal from './components/MappingModal.vue'
import { ref } from 'vue'

const store = useMappingStore()
const showModal = ref(false)
const editingMapping = ref<typeof store.mappings[0] | null>(null)

onMounted(() => {
  store.fetchMappings()
})

function handleAdd() {
  editingMapping.value = null
  showModal.value = true
}

function handleEdit(mapping: typeof store.mappings[0]) {
  editingMapping.value = { ...mapping }
  showModal.value = true
}

function handleClose() {
  showModal.value = false
  editingMapping.value = null
}

async function handleSave(mapping: typeof store.mappings[0]) {
  if (editingMapping.value) {
    await store.updateMapping(mapping)
  } else {
    await store.addMapping(mapping)
  }
  handleClose()
}
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <header class="bg-white shadow-sm">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
        <h1 class="text-2xl font-semibold text-gray-900">Port Forward Manager</h1>
      </div>
    </header>

    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <div class="mb-6">
        <button
          @click="handleAdd"
          class="inline-flex items-center px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors shadow-sm"
        >
          <svg class="w-5 h-5 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          Add Mapping
        </button>
      </div>

      <MappingList
        :mappings="store.mappings"
        :loading="store.loading"
        @edit="handleEdit"
        @delete="store.deleteMapping"
        @refresh="store.fetchMappings"
      />

      <MappingModal
        v-if="showModal"
        :mapping="editingMapping"
        @close="handleClose"
        @save="handleSave"
      />
    </main>
  </div>
</template>
