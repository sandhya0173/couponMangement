# Coupon Management API

A RESTful API to manage and apply different types of discount coupons (cart-wise, product-wise, and BxGy) for an e-commerce platform.

## Table of Contents
- [Overview](#overview)
- [Getting Started](#getting-started)
- [API Endpoints](#api-endpoints)
- [Coupon Types](#coupon-types)
- [Implemented Cases](#implemented-cases)
- [Unimplemented Cases](#unimplemented-cases)
- [Assumptions](#assumptions)
- [Limitations](#limitations)
- [Future Improvements](#future-improvements)

---

## Overview

This API allows e-commerce platforms to:
- Create, read, update, and delete coupons
- Fetch applicable coupons for a given cart
- Apply coupons to a cart and calculate discounts

### Tech Stack
- **Language**: Go 1.21+
- **Framework**: Chi (lightweight HTTP router)
- **Database**: In-memory storage (easily extendable to persistent storage)
- **Architecture**: Clean architecture with separate layers (Controller → Service → Repository)

---

## Getting Started

### Prerequisites
- Go 1.21 or higher

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd couponManagement

# Install dependencies
go mod tidy

# Run the server
go run main.go
```

The server will start on `http://localhost:8080`

### Running Tests
```bash
go test ./... -v
```

---

## API Endpoints

### Coupon CRUD Operations

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/coupons` | Create a new coupon |
| GET | `/coupons` | Retrieve all coupons |
| GET | `/coupons/{id}` | Retrieve a specific coupon |
| PUT | `/coupons/{id}` | Update a specific coupon |
| DELETE | `/coupons/{id}` | Delete a specific coupon |

### Cart Operations

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/applicable-coupons` | Get all applicable coupons for a cart |
| POST | `/apply-coupon/{id}` | Apply a specific coupon to a cart |

---

## Coupon Types

### 1. Cart-wise Coupons
Apply a percentage discount to the entire cart when total exceeds a threshold.

**Request Example:**
```json
{
  "type": "cart-wise",
  "details": {
    "threshold": 100,
    "discount": 10
  },
  "description": "10% off on orders above Rs. 100"
}
```

### 2. Product-wise Coupons
Apply a percentage discount to a specific product.

**Request Example:**
```json
{
  "type": "product-wise",
  "details": {
    "product_id": 1,
    "discount": 20
  },
  "description": "20% off on Product 1"
}
```

### 3. BxGy (Buy X Get Y) Coupons
Buy a specified quantity from "buy" products and get products from "get" array free.

**Request Example:**
```json
{
  "type": "bxgy",
  "details": {
    "buy_products": [
      {"product_id": 1, "quantity": 3},
      {"product_id": 2, "quantity": 3}
    ],
    "get_products": [
      {"product_id": 3, "quantity": 1}
    ],
    "repition_limit": 2
  },
  "description": "Buy 6 items from products 1 & 2, get 2 of product 3 free"
}
```

---

## Implemented Cases

### Cart-wise Coupons
1. **Basic threshold discount**: 10% off on carts over Rs. 100
2. **Variable percentage discounts**: Support for any discount percentage (1-100%)
3. **Configurable thresholds**: Any positive threshold amount
4. **Proportional discount distribution**: Discount distributed across items based on their value

### Product-wise Coupons
1. **Single product discount**: 20% off on specific product
2. **Any discount percentage**: Support for 1-100% discount
3. **Product validation**: Check if product exists in cart before applying

### BxGy Coupons
1. **Basic BxGy logic**: Buy X products, get Y products free
2. **Multiple buy products**: Buy from multiple product options
3. **Multiple get products**: Get multiple products free
4. **Repetition limits**: Limit how many times the coupon can be applied
5. **Lowest price free first**: When giving free products, start with lowest priced items

### General Features
1. **Coupon expiration dates**: Support for optional expiration dates
2. **Active/Inactive status**: Coupons can be deactivated
3. **Validation**: Input validation for all coupon types
4. **Error handling**: Comprehensive error responses
5. **Applicable coupons listing**: Show all valid coupons with expected discount

---

## Unimplemented Cases

### Cart-wise Coupons (Not Implemented)
1. **Flat amount discount**: Rs. 50 off on carts over Rs. 500
2. **Tiered discounts**: Different discounts for different cart value ranges
3. **Category-based cart total**: Threshold based on specific category totals
4. **First-time user discount**: Higher discount for new customers
5. **Time-based discounts**: Happy hour or flash sale discounts
6. **Minimum items threshold**: Discount requires minimum number of items
7. **Maximum discount cap**: 20% off but max Rs. 200

### Product-wise Coupons (Not Implemented)
1. **Category-wide discount**: 15% off all electronics
2. **Brand-specific discount**: 10% off all Nike products
3. **Quantity-based product discount**: Buy 2+ get 10% off each
4. **Multiple product discount**: List of products with same discount
5. **Bundle pricing**: Buy products A, B, C together for Rs. 999
6. **Exclude products**: Apply to all except certain products
7. **Seller-specific discount**: 10% off all products from seller X

### BxGy Coupons (Not Implemented)
1. **Percentage-based free**: Buy 2, get 3rd at 50% off
2. **Same product BxGy**: Buy 2 of same product, get 1 free
3. **Cross-category BxGy**: Buy from category A, get from category B free
4. **Weighted free product selection**: Give free based on customer preference
5. **BxGy with minimum quantity**: Buy 2 of X minimum 3 qty each
6. **Progressive BxGy**: Buy 2 get 1, buy 4 get 3, buy 6 get 5
7. **Mixed discount BxGy**: Buy 2 get 1 free + 10% off second

### Stacking & Combinations (Not Implemented)
1. **Stackable coupons**: Allow multiple coupons on same order
2. **Exclusive coupons**: Mark coupons that cannot be combined
3. **Best coupon auto-select**: Automatically apply best coupon
4. **Coupon priority**: Define order of coupon application
5. **Pre-discount vs post-discount stacking**: Apply on original or discounted price

### User & Usage Limits (Not Implemented)
1. **Per-user limits**: Coupon can be used only 3 times per user
2. **Global usage limits**: Coupon valid for first 1000 uses
3. **User segments**: Coupons for premium/VIP users only
4. **New user only**: First order discount
5. **Referral coupons**: Apply only for referred users
6. **Loyalty points integration**: Redeem points as discount

### Time & Location Based (Not Implemented)
1. **Date range validity**: Valid only from Jan 1-15
2. **Day of week restrictions**: Valid only on weekends
3. **Time of day restrictions**: Valid 6PM-9PM only
4. **Seasonal coupons**: Black Friday, Diwali specials
5. **Location-based**: Valid only for certain delivery areas
6. **Store-specific**: Valid only in certain stores/warehouses

### Payment & Delivery (Not Implemented)
1. **Payment method discount**: Extra 5% off on UPI
2. **Bank card offers**: 10% off on HDFC cards
3. **COD exclusions**: Not valid for cash on delivery
4. **Free shipping threshold**: Free delivery over Rs. 499
5. **Delivery speed based**: 5% off on standard delivery

### Advanced Features (Not Implemented)
1. **Coupon codes**: User-entered promo codes
2. **Auto-generated unique codes**: Personalized coupon codes
3. **Coupon analytics**: Track usage, revenue impact
4. **A/B testing support**: Test different discount values
5. **Fraud prevention**: Detect coupon abuse patterns
6. **Coupon sharing prevention**: One-time use links
7. **Partial redemption**: Use Rs. 50 of Rs. 100 coupon now

---

## Assumptions

### General Assumptions
1. **Single currency**: All prices are in the same currency (no conversion needed)
2. **Atomic operations**: Cart state doesn't change during coupon evaluation
3. **Price integrity**: Product prices are accurate and final (no dynamic pricing)
4. **Valid product IDs**: Product IDs in coupons exist in the product catalog
5. **No tax considerations**: Discounts apply on pre-tax amounts

### Cart-wise Coupon Assumptions
1. **Threshold check**: Uses sum of (price × quantity) for all items
2. **Before discount**: Threshold is checked on original cart total, not discounted
3. **Percentage based**: Discount is always a percentage, not flat amount

### Product-wise Coupon Assumptions
1. **All quantities**: Discount applies to all quantities of the product in cart
2. **Single product**: Each product-wise coupon targets exactly one product
3. **No category mapping**: Products are identified by ID only, no category structure

### BxGy Coupon Assumptions
1. **Pool-based buy**: Buy products can be any mix from the buy array totaling required quantity
2. **Lowest priced free**: Free products are given starting from lowest priced items
3. **In-cart requirement**: Both buy and get products must be in the cart
4. **Full sets only**: Partial sets don't qualify (must meet full buy requirement)
5. **Get product quantity limit**: Free quantity cannot exceed available quantity in cart

### Validation Assumptions
1. **Discount range**: Discount percentage must be between 0 and 100
2. **Positive values**: Thresholds, quantities, and prices must be positive
3. **Non-empty arrays**: BxGy requires at least one buy and one get product

---

## Limitations

### Current Implementation Limitations

1. **In-memory storage**: Data is lost on server restart
   - *Workaround*: Can be replaced with any database implementing the Repository interface

2. **No authentication/authorization**: All endpoints are public
   - *Workaround*: Add middleware for JWT/OAuth validation

3. **Single coupon per cart**: Only one coupon can be applied at a time
   - *Impact*: Users cannot stack multiple coupons

4. **No coupon codes**: Coupons are applied by ID, not user-friendly codes
   - *Impact*: Users need to know coupon IDs

5. **No product catalog integration**: Product existence is not validated
   - *Impact*: Invalid product IDs in coupons won't be caught until application

6. **No user context**: Coupons are not tied to users
   - *Impact*: Cannot implement per-user limits or personalized coupons

7. **Synchronous processing**: All operations are blocking
   - *Impact*: May cause latency for large carts with many coupons

8. **No pagination**: Get all coupons returns entire list
   - *Impact*: Performance issues with large number of coupons

9. **No caching**: Coupon lookups hit storage directly
   - *Impact*: Higher latency, more database load

10. **No soft delete**: Deleted coupons are permanently removed
    - *Impact*: Cannot restore deleted coupons, breaks referential integrity

### BxGy Specific Limitations

1. **Pool-based calculation**: Total quantity from buy products is used, not per-product requirements
2. **No weighted free selection**: Cannot prefer certain get products over others
3. **No partial sets**: If cart has 5 buy products but needs 6, no discount applies

### Performance Limitations

1. **O(n) coupon lookup**: Checking applicable coupons iterates through all coupons
2. **No indexing**: Cannot efficiently query coupons by type, expiration, etc.
3. **Memory bound**: All coupons must fit in memory

---

## Future Improvements

### High Priority
1. **Persistent storage**: Add PostgreSQL/MongoDB implementation
2. **Coupon codes**: Support user-friendly alphanumeric codes
3. **User authentication**: JWT-based auth with per-user coupon limits
4. **Coupon stacking**: Allow combining compatible coupons
5. **Flat amount discounts**: Support fixed value discounts

### Medium Priority
1. **Category support**: Apply coupons to product categories
2. **Usage tracking**: Track coupon usage count and limits
3. **Caching layer**: Redis cache for frequently accessed coupons
4. **Pagination & filtering**: For coupon listing endpoints
5. **Soft delete**: Mark coupons as deleted instead of removing

### Low Priority
1. **Analytics dashboard**: Usage metrics, revenue impact
2. **Fraud detection**: Rate limiting, suspicious pattern detection
3. **A/B testing**: Support for experiment different discount values
4. **Webhook notifications**: Notify external systems on coupon events
5. **Bulk operations**: Create/update multiple coupons at once

---

## Example API Calls

### Create a Cart-wise Coupon
```bash
curl -X POST http://localhost:8080/coupons \
  -H "Content-Type: application/json" \
  -d '{
    "type": "cart-wise",
    "details": {
      "threshold": 100,
      "discount": 10
    }
  }'
```

### Get Applicable Coupons
```bash
curl -X POST http://localhost:8080/applicable-coupons \
  -H "Content-Type: application/json" \
  -d '{
    "cart": {
      "items": [
        {"product_id": 1, "quantity": 6, "price": 50},
        {"product_id": 2, "quantity": 3, "price": 30},
        {"product_id": 3, "quantity": 2, "price": 25}
      ]
    }
  }'
```

### Apply a Coupon
```bash
curl -X POST http://localhost:8080/apply-coupon/{coupon-id} \
  -H "Content-Type: application/json" \
  -d '{
    "cart": {
      "items": [
        {"product_id": 1, "quantity": 6, "price": 50},
        {"product_id": 2, "quantity": 3, "price": 30},
        {"product_id": 3, "quantity": 2, "price": 25}
      ]
    }
  }'
```

---

## License

MIT License
