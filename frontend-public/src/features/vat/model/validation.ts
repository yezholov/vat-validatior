const VAT_MIN_LENGTH = 3
const VAT_MAX_LENGTH = 20

const VAT_REGEX_MAP: Record<string, RegExp> = {
  AT: /^U[0-9]{8}$/,
  BE: /^(0[0-9]{9}|[0-9]{10})$/,
  BG: /^[0-9]{9,10}$/,
  CY: /^[0-9]{8}[A-Z]$/,
  CZ: /^[0-9]{8,10}$/,
  DE: /^[0-9]{9}$/,
  DK: /^[0-9]{8}$/,
  EE: /^[0-9]{9}$/,
  EL: /^[0-9]{9}$/,
  ES: /^[A-Z0-9][0-9]{7}[A-Z0-9]$/,
  FI: /^[0-9]{8}$/,
  FR: /^[A-Z0-9]{2}[0-9]{9}$/,
  HR: /^[0-9]{11}$/,
  HU: /^[0-9]{8}$/,
  IE: /^([0-9]{7}[A-Z]{1,2}|[0-9][A-Z0-9][0-9]{5}[A-Z])$/,
  IT: /^[0-9]{11}$/,
  LT: /^([0-9]{9}|[0-9]{12})$/,
  LU: /^[0-9]{8}$/,
  LV: /^[0-9]{11}$/,
  MT: /^[0-9]{8}$/,
  NL: /^[0-9]{9}B[0-9]{2}$/,
  PL: /^[0-9]{10}$/,
  PT: /^[0-9]{9}$/,
  RO: /^[0-9]{2,10}$/,
  SE: /^[0-9]{12}$/,
  SI: /^[0-9]{8}$/,
  SK: /^[0-9]{10}$/,
  XI: /^[0-9]{9}$/,
}

export function normalizeVatNumber(rawValue: string): string {
  return rawValue.trim().toUpperCase().replace(/[^A-Z0-9]/g, '')
}

export function validateVatFormat(rawValue: string): string | null {
  const vatNumber = normalizeVatNumber(rawValue)

  if (vatNumber.length < VAT_MIN_LENGTH) {
    return 'VAT number is too short (minimum 3 characters).'
  }

  if (vatNumber.length > VAT_MAX_LENGTH) {
    return 'VAT number is too long (maximum 20 characters).'
  }

  const countryCode = vatNumber.slice(0, 2)
  const body = vatNumber.slice(2)

  if (!/^[A-Z]{2}$/.test(countryCode)) {
    return 'VAT must start with a 2-letter country code.'
  }

  const countryRegex = VAT_REGEX_MAP[countryCode]
  if (!countryRegex) {
    return 'Unsupported VAT country code.'
  }

  if (!countryRegex.test(body)) {
    return `Invalid VAT format for country code ${countryCode}.`
  }

  return null
}
