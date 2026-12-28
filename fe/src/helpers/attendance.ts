type TBadge = { label: string; color: 'primary' | 'success' | 'danger' | 'warning' | 'neutral' }

const statusMap: Record<string, TBadge> = {
  present: { label: 'Hadir', color: 'success' },
  late: { label: 'Terlambat', color: 'warning' },
  absent: { label: 'Tidak Hadir', color: 'danger' },
}

const statusOutMap: Record<string, TBadge> = {
  on_time: { label: 'Tepat Waktu', color: 'success' },
  early_leave: { label: 'Pulang Cepat', color: 'warning' },
  forgot: { label: 'Lupa Check-out', color: 'danger' },
}

const methodMap: Record<string, string> = { gps: 'GPS', qr: 'QR Code', manual: 'Koreksi HR' }

export function getStatusBadge(status: string): TBadge {
  return statusMap[status] || { label: status, color: 'neutral' }
}

export function getStatusOutBadge(statusOut?: string): TBadge | null {
  return (statusOut && statusOutMap[statusOut]) || null
}

export function getMethodLabel(method?: string): string {
  return (method && methodMap[method]) || '-'
}
