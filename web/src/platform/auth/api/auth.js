import request from '@/common/http/request'

/**
 * 认证相关API
 */

// 登录
export function login(data) {
    return request({
        url: '/admin/login',
        method: 'post',
        data
    })
}

// 登出
export function logout() {
    return request({
        url: '/admin/logout',
        method: 'post'
    })
}

export function recoverPassword(data) {
    return request({ url: '/admin/login/recover', method: 'post', data })
}
