# Keyword Rank Tracker - Environment Variables Guide

## Quick Start (Development)

Copy `.env.example` to `.env` and fill in the values:

```bash
cp .env.example .env
```

## Required Variables

### Database & Cache
```bash
# PostgreSQL - Required
DATABASE_URL=postgresql://krt_user:krt_password@localhost:5432/keywordtracker?sslmode=disable

# Redis - Required
REDIS_URL=redis://localhost:6379/0
```

### Authentication (JWT)
```bash
# Generate secure random strings (use: openssl rand -base64 32)
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_ADMIN_SECRET=your-admin-secret-key-change-this-in-production
```

## Optional Variables

### Google Ads API (for search volumes)
To get these credentials:
1. Go to https://ads.google.com/aw/apicenter
2. Apply for API access (takes 1-2 business days)
3. Create OAuth2 credentials in Google Cloud Console
4. Generate refresh token

```bash
GOOGLE_ADS_DEVELOPER_TOKEN=your-developer-token-from-google
GOOGLE_ADS_CLIENT_ID=your-oauth-client-id
GOOGLE_ADS_CLIENT_SECRET=your-oauth-client-secret
GOOGLE_ADS_REFRESH_TOKEN=your-refresh-token
GOOGLE_ADS_CUSTOMER_ID=your-customer-id-without-dashes
```

### Stripe (for payments)
1. Create account at https://stripe.com
2. Get API keys from Dashboard
3. Create a product and price in Stripe Dashboard

```bash
# Test keys (use these for development)
STRIPE_SECRET_KEY=sk_test_your_stripe_secret_key
STRIPE_WEBHOOK_SECRET=whsec_your_webhook_secret
STRIPE_PRICE_ID=price_your_price_id

# For production, use live keys:
# STRIPE_SECRET_KEY=sk_live_your_live_key
# STRIPE_WEBHOOK_SECRET=whsec_your_live_webhook_secret
```

### SendGrid (for email notifications - optional)
```bash
SENDGRID_API_KEY=SG.your_sendgrid_api_key
```

## Environment-Specific Configurations

### Development (.env)
```bash
APP_ENV=development
APP_PORT=8080
TIMEZONE=Asia/Tokyo
```

### Production (.env.production)
```bash
APP_ENV=production
APP_PORT=8080
TIMEZONE=Asia/Tokyo

# Use SSL for database
DATABASE_URL=postgresql://user:pass@host:5432/dbname?sslmode=require

# Stronger secrets
JWT_SECRET=very-long-random-string-min-32-chars
JWT_ADMIN_SECRET=different-long-random-string-min-32-chars
```

## Docker Environment

When using Docker, you can:

1. **Use .env file:**
   ```bash
   docker-compose --env-file .env up
   ```

2. **Set inline (for CI/CD):**
   ```bash
   export DATABASE_URL="postgresql://..."
   export JWT_SECRET="..."
   docker-compose up
   ```

3. **Use Docker secrets (production):**
   Create `secrets/` directory with files:
   - `jwt_secret`
   - `db_password`
   
   Then in docker-compose.yml:
   ```yaml
   secrets:
     - source: jwt_secret
       target: /run/secrets/jwt_secret
   ```

## Generating Secure Secrets

### macOS/Linux
```bash
# Generate JWT secrets
openssl rand -base64 32

# Generate password
openssl rand -base64 24
```

### Windows (PowerShell)
```powershell
# Generate JWT secrets
-join ((65..90) + (97..122) + (48..57) | Get-Random -Count 32 | % {[char]$_})
```

## Security Best Practices

1. **Never commit .env to git** (already in .gitignore)
2. **Use different secrets for dev/prod**
3. **Rotate secrets periodically**
4. **Use strong passwords** (min 20 chars)
5. **Enable SSL in production**

## Testing Without Real APIs

If you don't have API credentials yet, the app works without them:

```bash
# Minimum required for development
DATABASE_URL=postgresql://krt_user:krt_password@localhost:5432/keywordtracker?sslmode=disable
REDIS_URL=redis://localhost:6379/0
JWT_SECRET=dev-secret-not-for-production
JWT_ADMIN_SECRET=admin-dev-secret
APP_ENV=development
APP_PORT=8080
TIMEZONE=Asia/Tokyo
```

The app will:
- ✅ Work with authentication
- ✅ Manage keywords
- ✅ Store rankings
- ⚠️ Use mock search volumes (no Google Ads API)
- ⚠️ Skip payments (no Stripe API)

## Environment Variable Priority

1. Shell environment variables (highest priority)
2. `.env` file
3. Default values in code (lowest priority)

## Troubleshooting

### "Invalid credentials" error
- Check JWT_SECRET is set correctly
- Both backend and frontend must use same secret

### "Cannot connect to database"
- Verify PostgreSQL is running: `docker-compose ps`
- Check DATABASE_URL format
- Ensure database exists: `createdb keywordtracker`

### "Google Ads API errors"
- Check all GOOGLE_ADS_* variables are set
- Verify developer token is approved by Google
- Ensure refresh token is valid (expires after 6 months)

### "Stripe webhook errors"
- Use correct webhook secret from Stripe Dashboard
- Ensure webhook endpoint is publicly accessible in production
- Use Stripe CLI for local webhook testing

## Example Complete .env File

```bash
# ==========================================
# Keyword Rank Tracker - Development Config
# ==========================================

# Database
DATABASE_URL=postgresql://krt_user:krt_password@localhost:5432/keywordtracker?sslmode=disable
REDIS_URL=redis://localhost:6379/0

# Authentication
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_ADMIN_SECRET=your-admin-secret-key-change-this-in-production

# Google Ads API (optional)
GOOGLE_ADS_DEVELOPER_TOKEN=
GOOGLE_ADS_CLIENT_ID=
GOOGLE_ADS_CLIENT_SECRET=
GOOGLE_ADS_REFRESH_TOKEN=
GOOGLE_ADS_CUSTOMER_ID=

# Stripe (optional)
STRIPE_SECRET_KEY=
STRIPE_WEBHOOK_SECRET=
STRIPE_PRICE_ID=

# SendGrid (optional)
SENDGRID_API_KEY=

# App Settings
APP_ENV=development
APP_PORT=8080
TIMEZONE=Asia/Tokyo
```