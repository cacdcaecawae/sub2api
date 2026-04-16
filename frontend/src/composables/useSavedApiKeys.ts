import { computed, ref } from 'vue'

export interface SavedApiKeyEntry {
  id: string
  key: string
  label: string
  maskedKey: string
  createdAt: string
  updatedAt: string
}

const SAVED_KEYS_STORAGE_KEY = 'sub2api.keyUsage.savedKeys'
const SELECTED_KEY_STORAGE_KEY = 'sub2api.keyUsage.selectedKeyId'

function loadSavedKeys(): SavedApiKeyEntry[] {
  const raw = localStorage.getItem(SAVED_KEYS_STORAGE_KEY)
  if (!raw) return []

  try {
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function loadSelectedKeyId(): string {
  return localStorage.getItem(SELECTED_KEY_STORAGE_KEY) || ''
}

function persistSavedKeys(savedKeys: SavedApiKeyEntry[], selectedKeyId: string) {
  localStorage.setItem(SAVED_KEYS_STORAGE_KEY, JSON.stringify(savedKeys))
  if (selectedKeyId) {
    localStorage.setItem(SELECTED_KEY_STORAGE_KEY, selectedKeyId)
  } else {
    localStorage.removeItem(SELECTED_KEY_STORAGE_KEY)
  }
}

function buildSavedKeyId(key: string) {
  return key.trim()
}

function fallbackMaskedKey(key: string) {
  const normalized = key.trim()
  if (normalized.length <= 14) return normalized
  return `${normalized.slice(0, 10)}...${normalized.slice(-4)}`
}

export function useSavedApiKeys() {
  const savedKeys = ref<SavedApiKeyEntry[]>(loadSavedKeys())
  const selectedKeyId = ref(loadSelectedKeyId())

  const selectedKey = computed(() => {
    return savedKeys.value.find((entry) => entry.id === selectedKeyId.value) || null
  })

  function saveKey(key: string, label: string, maskedKey?: string) {
    const normalized = key.trim()
    const now = new Date().toISOString()
    const id = buildSavedKeyId(normalized)
    const existing = savedKeys.value.find((entry) => entry.id === id)

    if (existing) {
      existing.key = normalized
      existing.label = label || existing.label || fallbackMaskedKey(normalized)
      existing.maskedKey = maskedKey || existing.maskedKey || fallbackMaskedKey(normalized)
      existing.updatedAt = now
    } else {
      savedKeys.value.unshift({
        id,
        key: normalized,
        label: label || fallbackMaskedKey(normalized),
        maskedKey: maskedKey || fallbackMaskedKey(normalized),
        createdAt: now,
        updatedAt: now,
      })
    }

    selectedKeyId.value = id
    persistSavedKeys(savedKeys.value, selectedKeyId.value)
    return savedKeys.value.find((entry) => entry.id === id)!
  }

  function selectKey(id: string) {
    selectedKeyId.value = id
    persistSavedKeys(savedKeys.value, selectedKeyId.value)
  }

  function removeKey(id: string) {
    savedKeys.value = savedKeys.value.filter((entry) => entry.id !== id)
    if (selectedKeyId.value === id) {
      selectedKeyId.value = savedKeys.value[0]?.id || ''
    }
    persistSavedKeys(savedKeys.value, selectedKeyId.value)
  }

  function selectedKeyValue() {
    return selectedKey.value?.key || ''
  }

  if (selectedKeyId.value && !selectedKey.value) {
    selectedKeyId.value = savedKeys.value[0]?.id || ''
    persistSavedKeys(savedKeys.value, selectedKeyId.value)
  }

  return {
    savedKeys,
    selectedKeyId,
    selectedKey,
    saveKey,
    selectKey,
    removeKey,
    selectedKeyValue,
  }
}
