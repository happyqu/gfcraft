import request from '@/common/http/request'

/**
 * 菜单管理API
 */

// 获取菜单列表
export function getMenuList(params) {
    return request({
        url: '/admin/menu/list',
        method: 'get',
        params
    })
}

// 获取用户菜单
export function getUserMenu(options = {}) {
    return request({
        url: '/admin/menu/user',
        method: 'get',
        ...options
    })
}

// 创建菜单
export function createMenu(data) {
    return request({
        url: '/admin/menu/create',
        method: 'post',
        data
    })
}

// 快速创建菜单
export function quickCreateMenu(data) {
    return request({
        url: '/admin/menu/quick-create',
        method: 'post',
        data
    })
}

// 更新菜单
export function updateMenu(data) {
    return request({
        url: '/admin/menu/update',
        method: 'put',
        data
    })
}

// 调整同级菜单排序
export function reorderMenu(data) {
    return request({
        url: '/admin/menu/reorder',
        method: 'put',
        data
    })
}

// 删除菜单
export function deleteMenu(id) {
    return request({
        url: '/admin/menu/delete',
        method: 'delete',
        data: { id }
    })
}

// 获取菜单详情
export function getMenuDetail(id) {
    return request({
        url: '/admin/menu/detail',
        method: 'get',
        params: { id }
    })
}

// 获取菜单关联角色
export function getMenuRoles(id) {
    return request({
        url: '/admin/menu/roles',
        method: 'get',
        params: { id }
    })
}

// 为菜单分配角色
export function assignMenuRoles(data) {
    return request({
        url: '/admin/menu/assign-roles',
        method: 'put',
        data
    })
}

// 导出菜单
export function exportMenu(params) {
    return request({
        url: '/admin/menu/export',
        method: 'get',
        params,
        responseType: 'blob' // 重要：响应类型为 blob
    })
}
