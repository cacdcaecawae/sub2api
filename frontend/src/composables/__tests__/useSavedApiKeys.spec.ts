import { describe, it, expect, beforeEach } from 'vitest'
import { useSavedApiKeys } from '@/composables/useSavedApiKeys'

describe('useSavedApiKeys', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('saves keys, restores the last selected key, and updates metadata on re-save', () => {
    const store = useSavedApiKeys()

    const first = store.saveKey('sk-first-1234567890', 'First Key', 'sk-first-12...7890')
    const second = store.saveKey('sk-second-abcdefghij', 'Second Key', 'sk-second-...ghij')

    expect(store.savedKeys.value).toHaveLength(2)
    expect(store.selectedKey.value?.id).toBe(second.id)
    expect(store.selectedKeyValue()).toBe('sk-second-abcdefghij')

    store.saveKey('sk-first-1234567890', 'Primary Key', 'sk-first-12...7890')

    expect(store.savedKeys.value).toHaveLength(2)
    expect(store.savedKeys.value.find((entry) => entry.id === first.id)?.label).toBe('Primary Key')

    const reloaded = useSavedApiKeys()
    expect(reloaded.savedKeys.value).toHaveLength(2)
    expect(reloaded.selectedKeyValue()).toBe('sk-first-1234567890')
  })

  it('removes the selected key and falls back to the next available saved key', () => {
    const store = useSavedApiKeys()

    const first = store.saveKey('sk-first-1234567890', 'First Key', 'sk-first-12...7890')
    const second = store.saveKey('sk-second-abcdefghij', 'Second Key', 'sk-second-...ghij')

    store.removeKey(second.id)

    expect(store.savedKeys.value).toHaveLength(1)
    expect(store.savedKeys.value[0].id).toBe(first.id)
    expect(store.selectedKey.value?.id).toBe(first.id)
    expect(store.selectedKeyValue()).toBe('sk-first-1234567890')

    store.removeKey(first.id)

    expect(store.savedKeys.value).toHaveLength(0)
    expect(store.selectedKey.value).toBeNull()
    expect(store.selectedKeyValue()).toBe('')
  })
})
