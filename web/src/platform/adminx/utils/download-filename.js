// Prefer the UTF-8 filename supplied by the export endpoint.
export function downloadFilename(disposition = '', fallback = 'export.csv') {
  const encoded = /filename\*\s*=\s*UTF-8''([^;]+)/i.exec(disposition)
  const plain = /filename\s*=\s*(?:"((?:\\.|[^"\\])*)"|([^;]+))/i.exec(disposition)
  let name = plain ? (plain[1] ?? plain[2].trim()).replace(/\\(.)/g, '$1') : ''
  if (encoded) {
    try { name = decodeURIComponent(encoded[1].trim()) } catch { /* Use the plain filename. */ }
  }
  return name ? name.split(/[\\/]/).pop().replace(/[\r\n]/g, '') || fallback : fallback
}
