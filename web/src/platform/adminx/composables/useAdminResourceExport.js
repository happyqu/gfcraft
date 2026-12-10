import { ElMessage } from 'element-plus'
import { exportAdminxRecords } from '@/platform/adminx/api/adminx'
import { downloadFilename } from '../utils/download-filename'
import { findOption, formatCsvCell } from '../utils/admin-resource-utils'

export function useAdminResourceExport({ baseUrl, schema, gridColumns, selectedRows, buildQueryParamsWithoutPage }) {
  const handleExport = async () => {
    try {
      const response = await exportAdminxRecords(baseUrl.value, {
        ...buildQueryParamsWithoutPage(),
        columns: gridColumns.value.filter(column => column.exportable !== false).map(column => column.field).join(',')
      })
      const filename = exportFilename()
      if (response instanceof Blob || response.blob instanceof Blob) {
        downloadBlob(response.blob || response, downloadFilename(response.disposition, filename))
        ElMessage.success('导出成功')
        return
      }
      const csv = buildCsv(response.list || [])
      downloadText(csv, filename)
      ElMessage.success('导出成功')
    } catch (error) {
      console.error('导出失败:', error)
    }
  }

  const handleExportSelectedRows = async () => {
    if (!selectedRows.value.length) {
      ElMessage.warning('请先选择数据')
      return
    }
    try {
      const params = {
        ...buildQueryParamsWithoutPage(),
        columns: gridColumns.value.filter(column => column.exportable !== false).map(column => column.field).join(','),
        ids: selectedRows.value.map(row => row.id).filter(Boolean).join(',')
      }
      const response = await exportAdminxRecords(baseUrl.value, params)
      const filename = exportFilename('已选')
      if (response instanceof Blob || response.blob instanceof Blob) {
        downloadBlob(response.blob || response, downloadFilename(response.disposition, filename))
        ElMessage.success('导出成功')
        return
      }
      const csv = buildCsv(response.list || [])
      downloadText(csv, filename)
      ElMessage.success('导出成功')
    } catch (error) {
      console.error('导出选中失败:', error)
    }
  }

  const buildCsv = (rows) => {
    const columns = schema.value?.export?.columns?.length ? schema.value.export.columns : gridColumns.value
    const blocked = new Set((schema.value?.grid?.columns || gridColumns.value).filter(column => column.exportable === false).map(column => column.field))
    const exportColumns = columns.filter(column => column.exportable !== false && !blocked.has(column.field))
    const headers = exportColumns.map(column => formatCsvCell(column.label))
    const body = rows.map(row => exportColumns.map(column => formatCsvCell(displayValue(column, row[column.field]))))
    return `\ufeff${[headers, ...body].map(line => line.join(',')).join('\n')}`
  }

  return {
    handleExport,
    handleExportSelectedRows
  }

  function exportFilename(suffix = '') {
    const baseName = schema.value?.export?.filename || schema.value?.title || '导出'
    return `${baseName}${suffix ? `_${suffix}` : ''}.csv`
  }
}

function displayValue(column, value) {
  const option = findOption(column, value)
  return option?.label ?? value ?? ''
}

function downloadText(text, filename) {
  const blob = new Blob([text], { type: 'text/csv;charset=utf-8;' })
  downloadBlob(blob, filename)
}

function downloadBlob(blob, filename) {
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)
}
