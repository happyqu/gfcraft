// Each loader owns its loading flag. Invalidated or superseded requests may
// complete, but cannot change the current resource's state.
export function createRequestState(loading) {
  let generation = 0
  return {
    begin() {
      loading.value = true
      return ++generation
    },
    isCurrent(token) {
      return token === generation
    },
    finish(token) {
      if (token === generation) loading.value = false
    },
    invalidate() {
      ++generation
      loading.value = false
    }
  }
}
