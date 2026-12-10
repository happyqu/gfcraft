// 物理删除只提交文件引用，磁盘与资源目录归属由服务端校验。
export async function removeUploadedFile(action, ref, request) {
  if (!action || !ref || String(ref).startsWith('data:')) return
  return request({
    url: `${String(action).replace(/\/+$/, '')}/delete`,
    method: 'post',
    data: { ref }
  })
}
