// Bentuk JSON API backend (PLAN.md bagian 7). Uang selalu number rupiah penuh; waktu ISO-8601 UTC string.

export interface Page<T> {
  items: T[];
  total: number;
}

export const COLORS = ["blue", "green", "red", "yellow", "purple", "orange", "pink", "brown", "gray", "black", "white"] as const;
export const SIZES = [
  "xs", "s", "m", "l", "xl", "xxl",
  "34", "35", "36", "37", "38", "39", "40", "41", "42", "43", "44", "45", "46", "47", "48",
] as const;
export type Color = (typeof COLORS)[number];
export type Size = (typeof SIZES)[number];

export const RETURN_REASONS = ["damaged", "wrong_item", "not_as_described", "size_issue", "other"] as const;
export type ReturnReason = (typeof RETURN_REASONS)[number];
export const RETURN_REASON_LABELS: Record<ReturnReason, string> = {
  damaged: "Barang rusak",
  wrong_item: "Barang salah",
  not_as_described: "Tidak sesuai deskripsi",
  size_issue: "Ukuran tidak cocok",
  other: "Lainnya",
};

export type OrderStatus = "pending_payment" | "paid" | "shipped" | "delivered" | "cancelled" | "refunded";
export type ReturnStatus = "requested" | "approved" | "shipped_back" | "received" | "refunded" | "rejected" | "cancelled";
export type RefundStatus = "pending" | "succeeded" | "failed";

export interface Category {
  id: number;
  name: string;
  slug: string;
  sizeGuide?: string;
}

export interface Sale {
  percent: number;
  startsAt: string;
  endsAt: string;
}

export interface Variant {
  /** Harga sebelum promo; terisi hanya saat promo berlaku (API publik). */
  compareAtPrice?: number | null;
  id: number;
  sku: string;
  size: string;
  color: string;
  price: number;
  stock: number;
}

export interface ProductSummary {
  id: number;
  name: string;
  slug: string;
  shortDescription: string;
  categorySlug: string;
  images: Record<string, string>;
  minPrice: number | null;
  maxPrice: number | null;
  /** Hanya dari daftar publik. */
  rating?: { average: number; count: number };
  sale?: { percent: number; endsAt: string } | null;
  compareAtMin?: number | null;
  compareAtMax?: number | null;
  createdAt: string;
}

/** Batas galeri produk; sama dengan maxPhotos di backend/internal/catalog. */
export const MAX_PRODUCT_PHOTOS = 10;

export interface ProductDetail {
  id: number;
  name: string;
  slug: string;
  shortDescription: string;
  description: string;
  categorySlug: string;
  /** Panduan ukuran kategorinya; lihat parseSizeGuide. */
  sizeGuide?: string;
  /** Publik: hanya saat berlaku. Admin: pengaturan tersimpan. */
  sale?: Sale | null;
  compareAtMin?: number | null;
  compareAtMax?: number | null;
  weightGrams: number;
  /** Foto utama per warna. */
  images: Record<string, string>;
  /** Galeri tambahan, urut tampil. */
  photos: string[];
  minPrice: number | null;
  maxPrice: number | null;
  variants: Variant[];
  /** Hanya dari API publik. */
  reviews?: ReviewSummary;
  createdAt: string;
}

/** Baris daftar produk admin. */
export interface AdminProductSummary {
  id: number;
  name: string;
  slug: string;
  categorySlug: string;
  minPrice: number | null;
  maxPrice: number | null;
  variantCount: number;
  totalStock: number;
  image: string;
  createdAt: string;
}

export interface CartValidationItem {
  variantId: number;
  found: boolean;
  available: boolean;
  name?: string;
  sku?: string;
  size?: string;
  color?: string;
  image?: string;
  price?: number;
  stock?: number;
}

export interface Address {
  recipientName: string;
  phone: string;
  address: string;
  district: string;
  city: string;
  province: string;
  postalCode: string;
  areaId?: string;
}

export interface ShippingRate {
  courier: string;
  service: string;
  price: number;
  estimatedDays: string;
}

export interface VoucherPreview {
  code: string;
  type: "percentage" | "fixed" | "free_shipping";
  subtotal: number;
  itemDiscount: number;
  shippingDiscount: number;
}

export interface CheckoutResponse {
  orderId: number;
  total: number;
  payment: { reference: string; redirectUrl: string; expiresAt: string };
}

export interface OrderSummary {
  id: number;
  status: OrderStatus;
  total: number;
  itemCount: number;
  /** Barang yang sudah diterima dan belum diulas. */
  toReview: number;
  createdAt: string;
}

/** Ulasan pembeli untuk satu barang pesanannya. */
export interface OwnReview {
  rating: number;
  body: string;
  photoUrls: string[];
  /** Disembunyikan toko dari halaman produk. */
  hidden: boolean;
}

export interface ProductReview {
  id: number;
  author: string;
  rating: number;
  body: string;
  photoUrls: string[];
  size: string;
  color: string;
  reply: string;
  createdAt: string;
}

export interface ReviewSummary {
  /** Satu angka di belakang koma; 0 bila belum ada ulasan. */
  average: number;
  count: number;
  /** stars[0] = jumlah bintang 1. */
  stars: number[];
  photos: string[];
  photoCount: number;
}

export interface AdminReviewItem {
  id: number;
  author: string;
  rating: number;
  body: string;
  photoCount: number;
  replied: boolean;
  hidden: boolean;
  productName: string;
  size: string;
  color: string;
  image: string;
  createdAt: string;
}

export interface AdminReviewDetail extends ProductReview {
  hidden: boolean;
  /** Pembeli mengubahnya setelah disembunyikan. */
  editedWhileHidden: boolean;
  orderId: number;
  customerEmail: string;
  productName: string;
  image: string;
  /** null bila produknya sudah dihapus. */
  product: ReviewSummary | null;
}

export interface OrderItem {
  id: number;
  productId: number | null;
  review: OwnReview | null;
  /** Boleh diulas atau diubah ulasannya sekarang. */
  reviewable: boolean;
  name: string;
  sku: string;
  size: string;
  color: string;
  image: string;
  price: number;
  quantity: number;
}

export interface OrderEvent {
  type: string;
  data: Record<string, unknown>;
  createdAt: string;
}

export interface RefundView {
  id: number;
  amount: number;
  status: RefundStatus;
  reason: string;
  createdAt: string;
}

export interface OrderView {
  id: number;
  status: OrderStatus;
  createdAt: string;
  deliveredAt: string | null;
  items: OrderItem[];
  subtotal: number;
  itemDiscount: number;
  shippingCost: number;
  shippingDiscount: number;
  total: number;
  refundedAmount: number;
  voucherCode: string | null;
  address: Omit<Address, "areaId">;
  shipment: { courier: string; service: string; trackingNumber: string; status: string } | null;
  payment: { status: string; expiresAt: string; redirectUrl: string | null } | null;
  refunds: RefundView[];
  returns: { id: number; status: ReturnStatus; createdAt: string }[];
  events: OrderEvent[];
  returnEligible: boolean;
  returnDeadline: string | null;
  /** Nama yang tampil di ulasan, misalnya "Rani P.". */
  reviewerName: string;
}

export interface AdminOrderView extends Omit<OrderView, "payment"> {
  customerEmail: string;
  customerName: string;
  userId: string;
  refundableAmount: number;
  payment: { status: string; expiresAt: string; redirectUrl: string | null; provider: string; reference: string } | null;
}

export interface AdminOrderSummary {
  id: number;
  status: OrderStatus;
  customerEmail: string;
  total: number;
  createdAt: string;
}

export interface PaymentStatus {
  orderId: number;
  status: string;
  amount: number;
  expiresAt: string;
  redirectUrl: string | null;
}

export interface ReturnSummary {
  id: number;
  orderId: number;
  status: ReturnStatus;
  reason: ReturnReason;
  createdAt: string;
}

export interface ReturnItem {
  id: number;
  orderItemId: number;
  name: string;
  size: string;
  color: string;
  quantity: number;
}

export interface ReturnDetail {
  id: number;
  orderId: number;
  status: ReturnStatus;
  reason: ReturnReason;
  description: string;
  photoUrls: string[];
  adminNote: string | null;
  courier: string | null;
  trackingNumber: string | null;
  items: ReturnItem[];
  timestamps: {
    requestedAt: string;
    approvedAt: string | null;
    rejectedAt: string | null;
    shippedBackAt: string | null;
    receivedAt: string | null;
    refundedAt: string | null;
    cancelledAt: string | null;
  };
}

export interface AdminReturnSummary extends ReturnSummary {
  customerEmail: string;
}

export interface AdminReturnDetail extends ReturnDetail {
  customerEmail: string;
  order: { total: number; subtotal: number; itemDiscount: number; refundableAmount: number };
  suggestedRefund: number;
}

export interface VoucherAdmin {
  id: number;
  code: string;
  type: "percentage" | "fixed" | "free_shipping";
  value: number;
  maxDiscount: number | null;
  minSubtotal: number;
  startsAt: string;
  endsAt: string;
  usageLimit: number | null;
  perUserLimit: number | null;
  isActive: boolean;
  usedCount: number;
  createdAt: string;
}

export interface InventoryVariant {
  variantId: number;
  productId: number;
  productName: string;
  sku: string;
  size: string;
  color: string;
  price: number;
  stock: number;
}

export interface Movement {
  id: number;
  variantId: number;
  sku: string;
  delta: number;
  reason: string;
  stockAfter: number;
  orderId: number | null;
  returnRequestId: number | null;
  adminUserId: string | null;
  note: string | null;
  createdAt: string;
}

/** Nilai periode berjalan, periode sebelumnya, dan rincian hariannya. */
export interface DashboardMetric {
  value: number;
  previous: number;
  daily: number[];
}

export interface DashboardSummary {
  days: number;
  revenue: DashboardMetric;
  orders: DashboardMetric;
  customers: DashboardMetric;
  categories: { name: string; value: number }[];
  provinces: { name: string; value: number }[];
  topProducts: { id: number; name: string; category: string; image: string; minPrice: number; maxPrice: number; quantity: number; amount: number }[];
  recentCustomers: { id: string; name: string; email: string; orders: number; firstOrderAt: string }[];
  recentOrders: { id: number; status: OrderStatus; total: number; customerName: string; customerEmail: string; productName: string; image: string; itemCount: number; createdAt: string }[];
  lowStock: { threshold: number; items: { variantId: number; sku: string; productName: string; size: string; color: string; image: string; stock: number }[] };
  returns: { id: number; orderId: number; status: ReturnStatus; reason: ReturnReason; productName: string; image: string; createdAt: string }[];
}

export interface AdminCounts {
  ordersToShip: number;
  pendingReturns: number;
  lowStock: number;
}

export interface ChartPoint {
  month: string;
  total: number;
  successful: number;
}

export interface AdminUser {
  id: string;
  firstName: string;
  lastName: string;
  username: string;
  email: string;
  createdAt: string;
  admin: boolean;
}

export interface AdminAudit {
  id: number;
  adminEmail: string;
  label: string;
  target: string;
  payload: Record<string, unknown>;
  createdAt: string;
}
