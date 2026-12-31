import assert from 'node:assert/strict'
import test from 'node:test'
import { normalizeAPIBaseURL, isAPIOrigin } from '../src/common/http/api-url.js'

test('API base defaults to the existing gateway and accepts independent endpoints', () => {
  assert.equal(normalizeAPIBaseURL(), '/api')
  assert.equal(normalizeAPIBaseURL('/gateway/api'), '/gateway/api')
  assert.equal(normalizeAPIBaseURL('https://api.example.com'), 'https://api.example.com/')
  assert.equal(normalizeAPIBaseURL('https://api.example.com/prefix'), 'https://api.example.com/prefix')
  for (const invalid of ['', '//evil.example', '/\\evil.example', 'ftp://api.example.com', 'https://user:pass@api.example.com', 'https://api.example.com?q=x', '/\t/evil.example', '/\n/evil.example', 'https://api.example.com/#', 'https://api.example.com/?']) {
    assert.throws(() => normalizeAPIBaseURL(invalid))
  }
})

test('only configured API origin receives automatic admin credentials', () => {
  const page = 'https://admin.example.com/dashboard'
  assert.equal(isAPIOrigin('/api/admin/login', '/api', page), true)
  assert.equal(isAPIOrigin('https://api.example.com/admin/user', 'https://api.example.com', page), true)
  assert.equal(isAPIOrigin('https://evil.example/admin/user', 'https://api.example.com', page), false)
  assert.equal(isAPIOrigin('//evil.example/admin/user', '/api', page), false)
  assert.equal(isAPIOrigin('http://api.example.com/admin/user', 'https://api.example.com', page), false)
})
