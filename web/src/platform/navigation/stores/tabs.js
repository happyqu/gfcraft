import { defineStore } from 'pinia'

const tabStorageKey = 'gfcraft:visited-tabs'

export const useTabsStore = defineStore('tabs', {
  state: () => ({
    visitedTabs: [],
    cachedViews: [],
    refreshKeys: {}
  }),
  
  actions: {
    restoreVisitedTabs(userId, resolveTab) {
      this.$reset()
      if (!userId) return

      try {
        const saved = JSON.parse(sessionStorage.getItem(tabStorageKey))
        if (saved?.userId !== userId || !Array.isArray(saved.tabs)) return

        for (const tab of saved.tabs) {
          if (typeof tab?.path !== 'string' || !tab.path.startsWith('/')) continue
          const resolvedTab = resolveTab(tab)
          if (resolvedTab) this.addVisitedTab(resolvedTab)
        }
      } catch {
        return
      }
    },

    saveVisitedTabs(userId) {
      if (!userId) return

      try {
        if (JSON.parse(localStorage.getItem('userInfo'))?.id !== userId) return
        const tabs = this.visitedTabs.map(({ path, name }) => ({ path, name }))
        sessionStorage.setItem(tabStorageKey, JSON.stringify({ userId, tabs }))
      } catch {
        return
      }
    },

    // 添加访问过的tab
    addVisitedTab(tab) {
      // 检查是否已存在
      if (this.visitedTabs.some(t => t.path === tab.path)) {
        return
      }
      
      // 添加到访问列表
      this.visitedTabs.push({
        name: tab.name,
        path: tab.path,
        title: tab.title,
        affix: tab.affix || false
      })
      
      // 添加到缓存列表
      if (!tab.affix && !this.cachedViews.includes(tab.name)) {
        this.cachedViews.push(tab.name)
      }
    },
    
    // 删除访问过的tab
    delVisitedTab(tab) {
      const index = this.visitedTabs.findIndex(t => t.path === tab.path)
      if (index > -1) {
        this.visitedTabs.splice(index, 1)
      }
      
      // 从缓存中删除
      const i = this.cachedViews.indexOf(tab.name)
      if (i > -1) {
        this.cachedViews.splice(i, 1)
      }
    },
    
    // 删除其他tab
    delOtherTabs(activeTab) {
      this.visitedTabs = this.visitedTabs.filter(tab => {
        return tab.affix || tab.path === activeTab.path
      })
      
      // 更新缓存
      this.cachedViews = this.visitedTabs
        .filter(tab => !tab.affix)
        .map(tab => tab.name)
    },
    
    // 删除所有tab
    delAllTabs() {
      this.visitedTabs = this.visitedTabs.filter(tab => tab.affix)
      this.cachedViews = []
    },
    
    // 刷新页面：更新内容区组件 key，强制当前路由视图重新挂载加载
    refreshPage(path) {
      const tab = this.visitedTabs.find(t => t.path === path)
      if (!tab) {
        return
      }

      const index = this.cachedViews.indexOf(tab.name)
      if (index > -1) {
        this.cachedViews.splice(index, 1)
      }

      this.refreshKeys[path] = Date.now()

      setTimeout(() => {
        if (!tab.affix && !this.cachedViews.includes(tab.name)) {
          this.cachedViews.push(tab.name)
        }
      }, 100)
    },

    getRefreshKey(path) {
      return this.refreshKeys[path] || 0
    },
    
    // 初始化固定tab
    initAffixTabs(routes) {
      const affixTabs = []
      routes.forEach(route => {
        if (route.meta && route.meta.affix) {
          affixTabs.push({
            name: route.name,
            path: route.path,
            title: route.meta.title,
            affix: true
          })
        }
      })
      
      // 添加固定tab
      affixTabs.forEach(tab => {
        if (!this.visitedTabs.some(t => t.path === tab.path)) {
          this.visitedTabs.push(tab)
        }
      })
    }
  }
})
