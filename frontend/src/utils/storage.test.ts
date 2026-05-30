import { describe, it, expect, beforeEach } from 'vitest'
import { readString, writeString, readJSON, writeJSON, readJSONArray, parseJSON } from './storage'

// Mock localStorage
const store: Record<string, string> = {}
if (typeof globalThis.localStorage === 'undefined') {
  (globalThis as Record<string, unknown>).localStorage = {
    getItem: (key: string) => store[key] ?? null,
    setItem: (key: string, value: string) => { store[key] = value },
    removeItem: (key: string) => { delete store[key] },
    clear: () => { for (const k of Object.keys(store)) delete store[k] },
  }
}

beforeEach(() => {
  localStorage.clear()
})

describe('readString', () => {
  it('returns stored value', () => {
    localStorage.setItem('key', 'value')
    expect(readString('key')).toBe('value')
  })

  it('returns fallback for missing key', () => {
    expect(readString('missing')).toBe('')
    expect(readString('missing', 'default')).toBe('default')
  })

  it('returns empty string for null (no fallback)', () => {
    expect(readString('missing')).toBe('')
  })
})

describe('writeString', () => {
  it('stores value', () => {
    writeString('key', 'value')
    expect(localStorage.getItem('key')).toBe('value')
  })

  it('overwrites existing value', () => {
    writeString('key', 'old')
    writeString('key', 'new')
    expect(localStorage.getItem('key')).toBe('new')
  })
})

describe('readJSON', () => {
  it('parses stored JSON', () => {
    localStorage.setItem('config', JSON.stringify({ a: 1, b: 'two' }))
    const result = readJSON<{ a: number; b: string }>('config', { a: 0, b: '' })
    expect(result.a).toBe(1)
    expect(result.b).toBe('two')
  })

  it('returns fallback for missing key', () => {
    const fallback = { x: 10 }
    expect(readJSON('missing', fallback)).toEqual(fallback)
  })

  it('returns fallback for invalid JSON', () => {
    localStorage.setItem('bad', 'not json {{{')
    const fallback = { x: 10 }
    expect(readJSON('bad', fallback)).toEqual(fallback)
  })
})

describe('writeJSON', () => {
  it('stores JSON string', () => {
    writeJSON('config', { a: 1 })
    expect(localStorage.getItem('config')).toBe('{"a":1}')
  })

  it('stores array', () => {
    writeJSON('list', [1, 2, 3])
    expect(localStorage.getItem('list')).toBe('[1,2,3]')
  })
})

describe('readJSONArray', () => {
  it('returns stored array', () => {
    localStorage.setItem('ids', JSON.stringify(['a', 'b', 'c']))
    expect(readJSONArray<string>('ids')).toEqual(['a', 'b', 'c'])
  })

  it('returns empty array for missing key', () => {
    expect(readJSONArray('missing')).toEqual([])
  })

  it('returns empty array for non-array JSON', () => {
    localStorage.setItem('obj', JSON.stringify({ a: 1 }))
    expect(readJSONArray('obj')).toEqual([])
  })
})

describe('parseJSON', () => {
  it('parses valid JSON', () => {
    expect(parseJSON('{"a":1}', { a: 0 })).toEqual({ a: 1 })
  })

  it('returns fallback for invalid JSON', () => {
    expect(parseJSON('invalid', { a: 0 })).toEqual({ a: 0 })
  })

  it('parses arrays', () => {
    expect(parseJSON('[1,2,3]', [])).toEqual([1, 2, 3])
  })

  it('parses primitives', () => {
    expect(parseJSON('42', 0)).toBe(42)
    expect(parseJSON('"hello"', '')).toBe('hello')
    expect(parseJSON('true', false)).toBe(true)
  })
})
