import axios from 'axios'

import { useAuthStore } from '@/store/auth'
import type {
  CartItem,
  Address,
  Order,
  Category,
  Offer,
  OfferStatus,
  AuthTokens,
  Image,
  ImageType,
  Product,
  ProductFields,
  CreateProductRequest,
  UpdateProductRequest,
  ProductFilters,
  UserRecord,
  UpdateCategoryRequest,
  UpdateAddress,
  AppConfig,
  ShippingZone,
  ExcludedShippingZone,
  RegistrationCode,
  CreateOrderConflict,
  PayOnDeliveryResponse,
  PendingOrderResult,
  StripeIntentResponse,
  PaymentOptions,
} from '@/types'
import type { Notification } from '@/types/notification'
import { API_URL as baseURL, REQUEST_TIMEOUT as timeout } from '@/utilities/env'

const apiClient = axios.create({
  baseURL,
  timeout,
  headers: {
    'Content-Type': 'application/json',
  },
})

let refreshing: Promise<string | null> | null = null

/**
 * Ensures the access token is valid and refreshes it if necessary.
 * @returns The access token if valid, otherwise null.
 */
async function ensureAccessToken(): Promise<string | null> {
  const authStore = useAuthStore()
  const { accessToken, setTokens, refreshToken, clearTokens, isTokenExpired } = authStore

  if (accessToken && !isTokenExpired()) {
    return accessToken
  }

  if (!refreshToken) return null

  // Concurrent requests share a single refresh call
  refreshing ??= getNewAccessToken(refreshToken)
    .then((authTokens: AuthTokens) => {
      setTokens(authTokens)
      return authTokens.token
    })
    .catch(() => {
      clearTokens()
      return null
    })
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

apiClient.interceptors.request.use(async (config) => {
  const token = await ensureAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

/**
 * Sign in with an email and password.
 * @example await login('user@example.com', 'password')
 */
export const login = async (email: string, password: string): Promise<AuthTokens> => {
  const response = await apiClient.post('/users/login', { email, password })
  return response.data
}

/**
 * Register a user with an email and password.
 * @example await register('user@example.com', 'password')
 */
export const register = async (email: string, password: string): Promise<void> => {
  const response = await apiClient.post('/register', { email, password })
  return response.data
}

/**
 * Confirm a registration code and return authentication tokens.
 * @example await registerConfirm('registration-code')
 */
export const registerConfirm = async (registrationCode: string): Promise<AuthTokens> => {
  const response = await apiClient.post('/register/confirm', {
    registration_code: registrationCode,
  })
  return response.data
}

/**
 * Generate a registration code for a user.
 * @example await createRegistrationCode('user-id')
 */
export const createRegistrationCode = async (userId: string): Promise<RegistrationCode> => {
  const response = await apiClient.post(`/register/${userId}/admin`)
  return response.data
}

/**
 * Request a password reset email.
 * @example await passwordReset('user@example.com')
 */
export const passwordReset = async (email: string): Promise<void> => {
  const response = await apiClient.post('/users/password-reset', { email })
  return response.data
}

/**
 * Set a new password using an emailed reset code.
 * @example await passwordUpdate('user@example.com', 'new-password', 'reset-code')
 */
export const passwordUpdate = async (
  email: string,
  newPassword: string,
  resetCode: string
): Promise<void> => {
  const response = await apiClient.post('/users/password-reset/confirm', {
    email,
    password: newPassword,
    reset_code: resetCode,
  })
  return response.data
}

/**
 * Change the signed-in user’s email and return authentication tokens.
 * @example await updateEmail('user@example.com')
 */
export const updateEmail = async (email: string): Promise<AuthTokens> => {
  const response = await apiClient.put('/users/change-email', { email })
  return response.data
}

/**
 * Change the signed-in user’s password and return authentication tokens.
 * @example await updatePassword('current-password', 'new-password')
 */
export const updatePassword = async (
  currentPassword: string,
  newPassword: string
): Promise<AuthTokens> => {
  const response = await apiClient.put('/users/change-password', {
    current_password: currentPassword,
    new_password: newPassword,
  })
  return response.data
}

/**
 * Set a password for a user who does not have one.
 * @example await setPassword('new-password')
 */
export const setPassword = async (newPassword: string): Promise<AuthTokens> => {
  const response = await apiClient.post('/users/set-password', {
    new_password: newPassword,
  })
  return response.data
}

/**
 * Sign out the current user.
 */
export const logout = async () => {
  const response = await apiClient.post('/users/logout')
  return response.data
}

/**
 * Exchange a refresh token for authentication tokens.
 * @example await getNewAccessToken('refresh-token')
 */
export const getNewAccessToken = async (refreshToken: string): Promise<AuthTokens> => {
  const response = await axios.post(
    `${baseURL}/users/refresh-token`,
    { refresh_token: refreshToken },
    { timeout }
  )
  return response.data
}

/**
 * Create an address and return the saved address.
 * @example await createAddress(address)
 */
export const createAddress = async (address: Address): Promise<Address> => {
  const response = await apiClient.post('/addresses', address)
  return response.data
}

/**
 * Update an address and return the saved address.
 * @example await updateAddress(address)
 */
export const updateAddress = async (address: UpdateAddress): Promise<Address> => {
  const response = await apiClient.put('/addresses', address)
  return response.data
}

/**
 * Delete an address by ID.
 * @example await removeUserAddress('address-id')
 */
export const removeUserAddress = async (addressId: string): Promise<void> => {
  return apiClient.delete(`/addresses/${addressId}`)
}

/**
 * Get products matching the supplied filters.
 * @param filters - Product filters and pagination options.
 * @returns The matching products.
 * @example await getProducts({ inStock: true, page: 1, limit: 10 })
 */
export const getProducts = async (filters: ProductFilters = {}): Promise<Product[]> => {
  const { categories = [], sortBy, inStock, page = 1, limit = 10, featured } = filters

  const params = new URLSearchParams()

  // Add pagination
  params.append('page', page.toString())
  params.append('limit', limit.toString())

  // Add categories
  categories.forEach((category: string) => params.append('category', category))

  // Add featured filter
  if (featured) {
    params.append('featured', 'true')
  }

  // Add sorting
  if (sortBy) {
    params.append('sort_by', sortBy)
  }

  // Add in-stock filter
  if (inStock !== undefined) {
    params.append('in_stock', inStock.toString())
  }

  const response = await apiClient.get(`/products?${params}`)
  return response.data
}

/**
 * Upload a product image, optionally requesting a transformation.
 * @example await uploadImage('product-id', file, 'hero', false, '')
 */
export const uploadImage = async (
  productId: string,
  file: File,
  type: ImageType,
  transform: boolean,
  prompt: string
): Promise<Image[]> => {
  const formData = new FormData()
  formData.append('image', file)
  formData.append('type', type)
  formData.append('prompt', prompt)
  const response = await apiClient.post(
    `/images/products/${productId}?transform=${transform}`,
    formData,
    {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    }
  )
  return response.data
}

/**
 * Delete an image by ID.
 * @example await removeImage('image-id')
 */
export const removeImage = async (id: string): Promise<void> => {
  await apiClient.delete(`/images/${id}`)
}

/**
 * Get a product by ID.
 * @example await getProductById('product-id')
 */
export const getProductById = async (id: string): Promise<Product> => {
  const response = await apiClient.get(`/products/${id}`)
  return response.data
}

/**
 * Create a guest user and return authentication tokens.
 */
export const createGuestUser = async (): Promise<AuthTokens> => {
  const response = await apiClient.post('/users/guest')
  return response.data
}

/**
 * Create a user and return the saved record.
 * @example await createUser(user)
 */
export const createUser = async (user: Partial<UserRecord>): Promise<UserRecord> => {
  const response = await apiClient.post('/users', user)
  return response.data
}

/**
 * Get a user by ID.
 * @example await getUser('user-id')
 */
export const getUser = async (userId: string): Promise<UserRecord> => {
  const response = await apiClient.get(`/users/${userId}`)
  return response.data
}

/**
 * Delete a user by ID.
 * @example await removeUser('user-id')
 */
export const removeUser = async (userId: string): Promise<void> => {
  await apiClient.delete(`/users/${userId}`)
}

/**
 * Get the current user’s cart items.
 */
export const getCart = async (): Promise<CartItem[]> => {
  const response = await apiClient.get('/carts')
  return response.data
}

/**
 * Add a product to the current user’s cart.
 * @example await addItemToCart('product-id')
 */
export const addItemToCart = async (productId: string) => {
  const response = await apiClient.post(`/carts/items/${productId}`)
  return response.data
}

/**
 * Remove a product from the current user’s cart.
 * @example await removeItemFromCart('product-id')
 */
export const removeItemFromCart = async (productId: string) => {
  const response = await apiClient.delete(`/carts/items/${productId}`)
  return response.data
}

/**
 * Remove all items from the current user’s cart.
 */
export const removeItemsFromCart = async () => {
  const response = await apiClient.delete('/carts')
  return response.data
}

/**
 * Update an order and return the saved order.
 * @example await updateOrder(order)
 */
export const updateOrder = async (order: Order): Promise<Order> => {
  const response = await apiClient.put('/orders', order)
  return response.data
}

/**
 * Create an order using a shipping address and an idempotency key.
 * @param shippingID - The shipping address ID.
 * @param idempotencyKey - Key used to identify retries of the same request.
 * @returns The pending order or a conflict containing items with insufficient stock.
 * @example await createOrder('address-id', 'unique-request-key')
 */
export const createOrder = async (
  shippingID: string,
  idempotencyKey: string
): Promise<PendingOrderResult | CreateOrderConflict> => {
  const params = new URLSearchParams()
  params.append('shipping_id', shippingID)

  const response = await apiClient.post(`/orders?${params}`, null, {
    headers: { 'Idempotency-Key': idempotencyKey },
    validateStatus: (status) => status === 201 || status === 409,
  })

  return response.status === 409
    ? { success: false, items: response.data }
    : { success: true, data: response.data }
}

/**
 * Create a Stripe payment intent for an order using an idempotency key.
 * @example await createStripeIntent('order-id', 'unique-request-key')
 */
export const createStripeIntent = async (
  orderId: string,
  idempotencyKey: string
): Promise<StripeIntentResponse> => {
  const response = await apiClient.post(`/orders/${orderId}/stripe/intent`, null, {
    headers: { 'Idempotency-Key': idempotencyKey },
  })
  return response.data
}

/**
 * Confirm pay on delivery for an order.
 * @example await confirmPayOnDelivery('order-id')
 */
export const confirmPayOnDelivery = async (orderId: string): Promise<PayOnDeliveryResponse> => {
  const response = await apiClient.post(`/orders/${orderId}/pay-on-delivery`)
  return response.data
}

/**
 * Get the enabled payment options.
 */
export const getPaymentMethods = async (): Promise<PaymentOptions> => {
  const response = await apiClient.get('/payment/methods')
  return response.data
}

/**
 * Get a page of users.
 * @example await getUsers(1, 50)
 */
export const getUsers = async (page: number = 1, limit: number = 50): Promise<UserRecord[]> => {
  const params = new URLSearchParams()
  params.append('page', page.toString())
  params.append('limit', limit.toString())

  const response = await apiClient.get(`/users?${params}`)
  return response.data
}

/**
 * Get a page of orders.
 * @example await getOrders(1, 50)
 */
export const getOrders = async (page: number = 1, limit: number = 50): Promise<Order[]> => {
  const params = new URLSearchParams()
  params.append('page', page.toString())
  params.append('limit', limit.toString())

  const response = await apiClient.get(`/orders?${params}`)
  return response.data
}

/**
 * Get the public view of an order by ID.
 * @example await getOrderPublic('order-id')
 */
export const getOrderPublic = async (orderId: string): Promise<Order> => {
  const response = await apiClient.get(`/orders/${orderId}/public`)
  return response.data
}

/**
 * Get the owner view of an order by ID.
 * @example await getOrderOwner('order-id')
 */
export const getOrderOwner = async (orderId: string): Promise<Order> => {
  const response = await apiClient.get(`/orders/${orderId}/owner`)
  return response.data
}

/**
 * Get the admin view of an order by ID.
 * @example await getOrderAdmin('order-id')
 */
export const getOrderAdmin = async (orderId: string): Promise<Order> => {
  const response = await apiClient.get(`/orders/${orderId}/admin`)
  return response.data
}

/**
 * Get a tax estimate for the current cart and destination.
 * @param country - Destination country code.
 * @param state - Destination state code, if applicable.
 * @returns The estimated tax amount in minor units.
 * @example await getTaxEstimate('US', 'CA')
 */
export const getTaxEstimate = async (
  country: string,
  state?: string
): Promise<{ tax_amount: number }> => {
  const params = new URLSearchParams()
  params.append('country', country)

  if (state) {
    params.append('state', state)
  }

  const response = await apiClient.get(`/tax/estimate?${params}`)
  return response.data
}

/**
 * Create a category and return the saved category.
 * @example await createCategory(category)
 */
export const createCategory = async (category: Partial<Category>): Promise<Category> => {
  const response = await apiClient.post('/categories', category)
  return response.data
}

/**
 * Update a category and return the saved category.
 * @example await updateCategory(category)
 */
export const updateCategory = async (category: UpdateCategoryRequest): Promise<Category> => {
  const response = await apiClient.put('/categories', category)
  return response.data
}

/**
 * Get the categories.
 */
export const getCategories = async (): Promise<Category[]> => {
  const response = await apiClient.get('/categories')
  return response.data
}

/**
 * Get a category by ID.
 * @example await getCategoryById('category-id')
 */
export const getCategoryById = async (categoryId: string): Promise<Category> => {
  const response = await apiClient.get(`/categories/${categoryId}`)
  return response.data
}

/**
 * Delete a category by ID.
 * @example await removeCategory('category-id')
 */
export const removeCategory = async (categoryId: string): Promise<void> => {
  await apiClient.delete(`/categories/${categoryId}`)
}

/**
 * Create a product and return the saved product.
 * @example await createProduct(product)
 */
export const createProduct = async (product: CreateProductRequest): Promise<Product> => {
  const reponse = await apiClient.post('/products', product)
  return reponse.data
}

/**
 * Delete a product by ID.
 * @example await removeProduct('product-id')
 */
export const removeProduct = async (productId: string): Promise<void> => {
  await apiClient.delete(`/products/${productId}`)
}

/**
 * Update a product and return the saved product.
 * @example await updateProduct(product)
 */
export const updateProduct = async (product: UpdateProductRequest): Promise<Product> => {
  const response = await apiClient.put('/products', product)
  return response.data
}

/**
 * Get the application configuration.
 */
export const getConfig = async (): Promise<AppConfig> => {
  const response = await apiClient.get('/config')
  return response.data
}

/**
 * Create a shipping zone.
 * @example await createShippingZone(shippingZone)
 */
export const createShippingZone = async (shippingZone: ShippingZone): Promise<void> => {
  const response = await apiClient.post('/shipping-zones', shippingZone)
  return response.data
}

/**
 * Get the configured shipping zones.
 */
export const getShippingZones = async (): Promise<ShippingZone[]> => {
  const response = await apiClient.get('/shipping-zones')
  return response.data
}

/**
 * Delete a shipping zone by ID.
 * @example await removeShippingZone('zone-id')
 */
export const removeShippingZone = async (zoneId: string): Promise<void> => {
  await apiClient.delete(`/shipping-zones/${zoneId}`)
}

/**
 * Create an excluded shipping zone.
 * @example await createExcludedShippingZone(excludedZone)
 */
export const createExcludedShippingZone = async (
  excludedZone: ExcludedShippingZone
): Promise<void> => {
  const response = await apiClient.post('/shipping-zones/excluded', excludedZone)
  return response.data
}

/**
 * Get the excluded shipping zones.
 */
export const getExcludedShippingZones = async (): Promise<ExcludedShippingZone[]> => {
  const response = await apiClient.get('/shipping-zones/excluded')
  return response.data
}

/**
 * Delete an excluded shipping zone by ID.
 * @example await removeExcludedShippingZone('zone-id')
 */
export const removeExcludedShippingZone = async (zoneId: string): Promise<void> => {
  await apiClient.delete(`/shipping-zones/excluded/${zoneId}`)
}

/**
 * Create an offer for a product.
 * @param productId - The product ID.
 * @param amount - Offer amount in minor units.
 * @param comment - Optional message to the seller.
 * @example await createOffer('product-id', 2500, 'Would you accept this offer?')
 */
export const createOffer = async (
  productId: string,
  amount: number,
  comment?: string
): Promise<void> => {
  const response = await apiClient.post(`/offers/${productId}/items`, {
    amount,
    ...(comment?.trim() && { comment }),
  })
  return response.data
}

/**
 * Update an offer’s status.
 * @example await updateOffer('offer-id', 'accepted')
 */
export const updateOffer = async (offerId: string, status: OfferStatus): Promise<void> => {
  const response = await apiClient.put(`/offers/${offerId}/${status}`)
  return response.data
}

/**
 * Get offers.
 */
export const getOffers = async (): Promise<Offer[]> => {
  const response = await apiClient.get('/offers')
  return response.data
}

/**
 * Get the owner view of an offer by ID.
 * @example await getOfferOwner('offer-id')
 */
export const getOfferOwner = async (id: string): Promise<Offer> => {
  const response = await apiClient.get(`/offers/${id}/owner`)
  return response.data
}

/**
 * Get the admin view of an offer by ID.
 * @example await getOfferAdmin('offer-id')
 */
export const getOfferAdmin = async (id: string): Promise<Offer> => {
  const response = await apiClient.get(`/offers/${id}/admin`)
  return response.data
}

/**
 * Get offers for a product.
 * @example await getOffersByProductId('product-id')
 */
export const getOffersByProductId = async (id: string): Promise<Offer[]> => {
  const response = await apiClient.get(`/offers/${id}/items`)
  return response.data
}

/**
 * Get notifications for the current user.
 */
export const getNotifications = async (): Promise<Notification[]> => {
  const response = await apiClient.get('/notifications')
  return response.data
}

/**
 * Get a notification by ID.
 * @example await getNotificationById('notification-id')
 */
export const getNotificationById = async (id: string): Promise<Notification> => {
  const response = await apiClient.get(`/notifications/${id}`)
  return response.data
}

/**
 * Delete a notification by ID.
 * @example await removeNotification('notification-id')
 */
export const removeNotification = async (id: string): Promise<void> => {
  await apiClient.delete(`/notifications/${id}`)
}

/**
 * Generate product fields using optional instructions.
 * @example await autofillProduct('product-id', 'Describe the materials')
 */
export const autofillProduct = async (
  productId: string,
  instructions = ''
): Promise<ProductFields> => {
  const response = await apiClient.post(`/products/${productId}/autofill`, { instructions })
  return response.data
}
