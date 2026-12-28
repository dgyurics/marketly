import { type Stripe } from '@stripe/stripe-js'
import { loadStripe } from '@stripe/stripe-js/pure'

import { getStripePublishableKey } from '@/utilities/config'

let stripePromise: Promise<Stripe | null> | undefined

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
