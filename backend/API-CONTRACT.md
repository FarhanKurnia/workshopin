# Workshopin API Contract

Base URL:
`/api/v1`

## Success Response

```json
{
  "success": true,
  "message": "Success",
  "data": {}
}
```

## Error Response

```json
{
  "success": false,
  "message": "Validation error",
  "errors": {}
}
```

# AUTH

## POST /auth/register

## POST /auth/login

# EVENTS

## GET /events

## POST /events

# PAYMENTS

## POST /payments/create

## POST /payments/webhook
