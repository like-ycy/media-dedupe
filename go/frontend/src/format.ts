export function byteParts(n = 0) {
  if (!n) return { amount: "0", unit: "B" }
  const units = ["B", "KB", "MB", "GB", "TB"]
  const i = Math.min(Math.floor(Math.log(n) / Math.log(1024)), units.length - 1)
  return { amount: (n / 1024 ** i).toFixed(i ? 1 : 0), unit: units[i] }
}

export function bytes(n = 0) {
  const { amount, unit } = byteParts(n)
  return `${amount} ${unit}`
}
