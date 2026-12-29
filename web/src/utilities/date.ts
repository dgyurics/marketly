import { getLocale } from './config'

const DEFAULT_DATE_OPTIONS: Intl.DateTimeFormatOptions = {
  year: 'numeric',
  month: 'numeric',
  day: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
}

/**
 * Format a date using the app's standard format
 * @param date - Date or date string to format
 * @param options - Date and time formatting options
 * @param locale - Locale code; defaults to the app locale
 * @returns The formatted date
 * @example formatDate('2024-01-15T12:00:00Z', { year: 'numeric', timeZone: 'UTC' }, 'en-US') // '2024'
 */
export function formatDate(
  date: string | Date,
  options: Intl.DateTimeFormatOptions = DEFAULT_DATE_OPTIONS,
  locale?: string
): string {
  const dateObj = typeof date === 'string' ? new Date(date) : date
  const targetLocale = locale ?? getLocale().language

  return dateObj.toLocaleString(targetLocale, options)
}

/**
 * Format date for display in tables/lists
 * @param date - Date or date string to format
 * @returns The formatted date and time
 * @example formatTableDate(new Date(2024, 0, 15, 12, 30)) // '1/15/2024, 12:30' in en-US
 */
export function formatTableDate(date: string | Date): string {
  return formatDate(date)
}

/**
 * Format date with shorter format (no time)
 * @param date - Date or date string to format
 * @returns The formatted date without a time
 * @example formatShortDate(new Date(2024, 0, 15)) // 'Jan 15, 2024' in en-US
 */
export function formatShortDate(date: string | Date): string {
  return formatDate(date, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  })
}
