import request from '@/common/http/request'

/**
 * 用户管理API
 */

// 获取用户列表
export function getUserList(params) {
    return request({
        url: '/admin/user/list',
        method: 'get',
        params
    })
}

// 创建用户
export function createUser(data) {
    return request({
        url: '/admin/user/create',
        method: 'post',
        data
    })
}

// 更新用户
export function updateUser(data) {
    return request({
        url: '/admin/user/update',
        method: 'put',
        data
    })
}

// 删除用户
export function deleteUser(id) {
    return request({
        url: '/admin/user/delete',
        method: 'delete',
        data: { id }
    })
}

// 获取用户详情
export function getUserDetail(id) {
    return request({
        url: '/admin/user/detail',
        method: 'get',
        params: { id }
    })
}

// 获取当前用户权限
export function getCurrentUserPermissions(options = {}) {
    return request({
        url: '/admin/user/current/permissions',
        method: 'get',
        ...options
    })
}

// 修改用户密码
export function changeUserPassword(data) {
    return request({
        url: '/admin/user/change-password',
        method: 'put',
        data
    })
}



// 修改当前用户密码
export function changeCurrentUserPassword(data) {
    return request({
        url: '/admin/user/current/password',
        method: 'put',
        data
    })
}

// 仅修改用户状态。
export function changeUserStatus(data) {
    return request({ url: '/admin/user/status', method: 'put', data })
}
