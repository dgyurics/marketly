import { type Stripe } from '@stripe/stripe-js'
import { loadStripe } from '@stripe/stripe-js/pure'

import { getStripePublishableKey } from '@/utilities/config'

let stripePromise: Promise<Stripe | null> | undefined

/**
 * Load Stripe using the configured publishable key, reusing the promise on later calls.
 * @returns A promise resolving to the Stripe instance, or null when unavailable on the server.
 */
export function getStripe() {
  if (!stripePromise) {
    loadStripe.setLoadParameters({ advancedFraudSignals: false })
    stripePromise = loadStripe(getStripePublishableKey(), {
      developerTools: {
        assistant: {
          enabled: false,
        },
      },
    })
  }
  return stripePromise
}
