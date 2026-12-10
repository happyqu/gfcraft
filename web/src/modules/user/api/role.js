import request from '@/common/http/request'

/**
 * 角色管理API
 */

// 获取角色列表
export function getRoleList(params) {
    return request({
        url: '/admin/role/list',
        method: 'get',
        params
    })
}

// 创建角色
export function createRole(data) {
    return request({
        url: '/admin/role/create',
        method: 'post',
        data
    })
}

// 更新角色
export function updateRole(data) {
    return request({
        url: '/admin/role/update',
        method: 'put',
        data
    })
}

// 删除角色
export function deleteRole(id) {
    return request({
        url: '/admin/role/delete',
        method: 'delete',
        data: { id }
    })
}

// 获取角色详情
export function getRoleDetail(id) {
    return request({
        url: '/admin/role/detail',
        method: 'get',
        params: { id }
    })
}

// 获取角色权限列表
export function getRolePermissions(id) {
    return request({
        url: '/admin/role/permissions',
        method: 'get',
        params: { id }
    })
}

// 为角色分配权限
export function assignRolePermissions(data) {
    return request({
        url: '/admin/role/assign-permissions',
        method: 'put',
        data
    })
}

// 获取可选择的特殊权限列表
export function getRoleCustomPermissionOptions() {
    return request({
        url: '/admin/role/custom-permissions',
        method: 'get'
    })
}

// 仅修改角色状态。
export function changeRoleStatus(data) {
    return request({ url: '/admin/role/status', method: 'put', data })
}
