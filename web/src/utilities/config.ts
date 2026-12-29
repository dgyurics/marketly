import { getConfig as fetchConfig } from '@/services/api'
import type { AppConfig, AssistantOptions, Locale, PaymentOptions } from '@/types'

let appConfig: AppConfig | null = null

/**
 * Initialize app config - call this once at app startup
 */
export async function initializeConfig(): Promise<void> {
  appConfig ??= await fetchConfig()
}

/**
 * Get cached app config (synchronous)
 * @returns The app config
 * @throws Error if config not initialized
 */
export function getAppConfig(): AppConfig {
  if (!appConfig) {
    throw new Error('Config not initialized. Call initializeConfig() first.')
  }
  return appConfig
}

/**
 * Get cached locale data (synchronous)
 * @returns The locale data
 * @throws Error if locale not initialized
 * @example getLocale().country_code // 'US' for a US store
 */
export function getLocale(): Locale {
  return getAppConfig().locale
}

/**
 * Get the payment options enabled for this deployment
 */
export function getPaymentOptions(): PaymentOptions {
  return getAppConfig().payment_options
}

/**
 * Get the assistant options for this deployment
 */
export function getAssistantOptions(): AssistantOptions {
  return getAppConfig().assistant_options
}

/**
 * Get the Stripe publishable key
 */
export function getStripePublishableKey(): string {
  return getAppConfig().stripe_publishable_key
}

/**
 * Get whether demo mode is enabled
 */
export function getTestMode(): boolean {
  return getAppConfig().test_mode
}

/**
 * Get currency for current locale
 * @example getCurrency() // 'USD' for a US store
 */
export function getCurrency(): string {
  return getLocale().currency
}

/**
 * Get minor units for current locale
 * @example getMinorUnits() // 2 for USD
 */
export function getMinorUnits(): number {
  return getLocale().minor_units
}

/**
 * Validate postal code using locale pattern
 * @param postalCode - Postal code to validate
 * @returns Whether the postal code matches the configured pattern
 * @example validatePostalCode('90210') // true for a US store
 */
export function validatePostalCode(postalCode: string): boolean {
  const locale = getLocale()
  const regex = new RegExp(locale.postal_code_pattern)
  return regex.test(postalCode)
}
