import { getLocale } from './config'

/**
 * Get currency configuration (lazy-loaded)
 */
function getCurrencyConfig() {
  const locale = getLocale()
  return {
    code: locale.currency,
    minorUnits: locale.minor_units,
  }
}

const DEFAULT_CURRENCY_OPTIONS: Intl.NumberFormatOptions = {
  style: 'currency',
  get currency() {
    return getCurrencyConfig().code
  },
} as const

/**
 * Get currency code for the application's configured locale
 * @returns The currency code
 * @example getCurrencyCode() // 'USD'
 */
export function getCurrencyCode(): string {
  return getCurrencyConfig().code
}

/**
 * Get the currency symbol for the application's configured locale
 * @returns The currency symbol
 * @example getCurrencySymbol() // '$' for USD in en-US
 */
export function getCurrencySymbol(): string {
  const locale = getLocale()
  return new Intl.NumberFormat(locale.language, {
    style: 'currency',
    currency: locale.currency,
  })
    .formatToParts(0)
    .find((part) => part.type === 'currency')!.value
}

/**
 * Get the input step size based on the currency's minor units
 * @returns The step size in major units
 * @example getCurrencyStep() // 0.01 for USD
 */
export function getCurrencyStep(): number {
  return 1 / 10 ** getCurrencyConfig().minorUnits
}

/**
 * Cache for NumberFormat instances to avoid recreating them
 */
const formatters = new Map<string, Intl.NumberFormat>()

/**
 * Get or create a cached NumberFormat instance
 * @param locale - The locale code
 * @param options - Intl.NumberFormat options
 * @returns A cached Intl.NumberFormat instance
 * @example getFormatter('en-US', { style: 'currency', currency: 'USD' })
 */
function getFormatter(locale: string, options: Intl.NumberFormatOptions): Intl.NumberFormat {
  const key = `${locale}-${JSON.stringify(options)}`
  if (!formatters.has(key)) {
    formatters.set(key, new Intl.NumberFormat(locale, options))
  }
  return formatters.get(key)!
}

// notation: 'compact': Order totals in admin dashboard ("$1.2M in sales")
// signDisplay: showing price changes or discounts ("+$5 increase")
// unit / unitDisplay: product specifications (weight: "2.5 kg", dimensions: "15 cm")

/**
 * Convert minor units to major units and format as currency
 * @param amount - Amount in minor units
 * @param options - Intl.NumberFormat options to customize formatting
 * @param locale - Locale code; defaults to the app locale
 * @returns Formatted currency string
 * @example formatCurrency(123456) // '$1,234.56' for USD in en-US
 * @example formatCurrency(123456, {}, 'en-US') // '$1,234.56' for USD
 */
export function formatCurrency(
  amount: number,
  options: Intl.NumberFormatOptions = {},
  locale?: string
): string {
  // 300 cents -> 3.00 dollars
  const majorAmount = amount / Math.pow(10, getCurrencyConfig().minorUnits)
  const targetLocale = locale ?? getLocale().language

  const formatOptions = {
    ...DEFAULT_CURRENCY_OPTIONS,
    ...options,
  }

  const formatter = getFormatter(targetLocale, formatOptions)
  return formatter.format(majorAmount)
}

/**
 * Format a price, displaying zero as "free" and omitting zero fractional digits
 * @param amount - Amount in minor units
 * @returns "free" if amount is zero, otherwise the formatted price
 * @example displayPrice(123456) // '$1,234.56' for USD in en-US
 */
export function displayPrice(amount: number): string {
  if (amount === 0) return 'free'

  const minorUnits = getCurrencyConfig().minorUnits
  const factor = Math.pow(10, minorUnits)
  const hasNoMinorPart = amount % factor === 0

  return formatCurrency(
    amount,
    hasNoMinorPart
      ? { minimumFractionDigits: 0, maximumFractionDigits: 0 }
      : { minimumFractionDigits: minorUnits, maximumFractionDigits: minorUnits }
  )
}

/**
 * Simple currency formatting with symbol (most common use case)
 * @param amount - Amount in minor units
 * @returns Formatted price with currency symbol
 * @example formatPrice(123456) // '$1,234.56' for USD in en-US
 */
export function formatPrice(amount: number): string {
  return formatCurrency(amount)
}

/**
 * Format currency without symbol
 * @param amount - Amount in minor units
 * @returns Formatted amount without currency symbol
 * @example formatAmount(123456) // '1,234.56' for USD in en-US
 */
export function formatAmount(amount: number): string {
  return formatCurrency(amount, { style: 'decimal' })
}

/**
 * Convert major units to minor units
 * @param amount - Amount in major units
 * @returns Amount in minor units
 * @example toMinorUnits(3) // 300 for USD
 */
export function toMinorUnits(amount: number): number {
  return Math.round(amount * Math.pow(10, getCurrencyConfig().minorUnits))
}

/**
 * Convert minor units to major units
 * @param amount - Amount in minor units
 * @returns Amount in major units
 * @example toMajorUnits(300) // 3 for USD
 */
export function toMajorUnits(amount: number): number {
  return amount / Math.pow(10, getCurrencyConfig().minorUnits)
}
