# Workshopin ERD

```dbml
# Workshopin ERD
Table users {
  id bigint [pk]
  role_id bigint
  uuid char(36) [unique]
  name varchar
  email varchar [unique]
  password varchar
  email_verified_at timestamp
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table role {
  id bigint [pk]
  uuid char(36) [unique]
  name varchar
  kd_role varchar
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp

}

Table bank{
  id bigint [pk]
  uuid char(36) [unique]
  bank_name varchar
  kd_bank varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

table bank_account_organizer{
  id bigint [pk]
  organizer_id bigint
  bank_id bigint
  uuid char(36) [unique]
  bank_account_name varchar
  bank_account_number varchar
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table organizers {
  id bigint [pk]
  uuid char(36) [unique]
  user_id bigint
  organization_name varchar
  description text
  verification_status enum('pending', 'approved', 'rejected')
  fraud_status enum('safe', 'review', 'blocked')
  instagram_url varchar
  website_url varchar
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table categories{
  id bigint [pk]
  uuid char(36) [unique]
  category_name varchar
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table events {
  id bigint [pk]
  category_id bigint
  organizer_id bigint
  uuid char(36) [unique]
  title varchar
  slug varchar [unique]
  description text
  event_type enum('online', 'offline', 'hybrid')
  banner_url varchar
  location varchar
  start_date datetime
  end_date datetime
  quota int
  visibility enum('draft', 'published', 'completed', 'cancelled')
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table tickets {
  id bigint [pk]
  uuid char(36) [unique]
  event_id bigint 
  name varchar
  description text
  price decimal
  quantity int
  sold_quantity int
  sales_start datetime
  sales_end datetime
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table participants {
  id bigint [pk]
  uuid char(36) [unique]
  user_id bigint 
  event_id bigint 
  ticket_id bigint
  participant_name varchar
  participant_email varchar
  participant_phone varchar
  attendance_status enum(
    'registered',
    'checked_in',
    'cancelled'
  )
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table transactions {
  id bigint [pk]
  uuid char(36) [unique]
  participant_id bigint
  payment_method enum(
    'qris',
    'va',
    'ewallet',
    'credit_card'
  )
  payment_gateway enum(
    'xendit',
    'midtrans'
  )
  external_reference varchar
  gross_amount decimal
  platform_fee decimal
  organizer_amount decimal
  payment_status enum(
    'pending',
    'paid',
    'expired',
    'failed',
    'refunded'
  )
  paid_at datetime
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table settlements {
  id bigint [pk]
  uuid char(36) [unique]
  organizer_id bigint 
  amount decimal
  settlement_status enum(
    'pending',
    'processing',
    'completed',
    'held'
  )
  requested_at datetime
  settled_at datetime
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table settlement_items {
  id bigint [pk]
  uuid char(36) [unique]
  settlement_id bigint
  transaction_id bigint 
  amount decimal
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
}

Table refunds {
  id bigint [pk]
  uuid char(36) [unique]
  transaction_id bigint
  refund_reason text
  refund_status enum(
    'pending',
    'approved',
    'rejected',
    'completed'
  )
  refunded_amount decimal
  requested_at datetime
  refunded_at datetime
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table support_tickets {
  id bigint [pk]
  uuid char(36) [unique]
  user_id bigint
  category enum(
    'platform_issue',
    'payment_issue',
    'organizer_issue'
  )
  subject varchar
  message text
  status enum(
    'open',
    'in_progress',
    'resolved',
    'closed'
  )
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp
}

Table event_checkins {
  id bigint [pk]
  uuid char(36) [unique]
  participant_id bigint
  checked_in_at datetime
  user_input varchar
  user_update varchar
  created_at timestamp
  updated_at timestamp
}

Ref: organizers.user_id > users.id

Ref: categories.id < events.category_id

Ref: bank.id < bank_account_organizer.bank_id

Ref: organizers.id < bank_account_organizer.organizer_id

Ref: role.id < users.role_id

Ref: events.organizer_id > organizers.id

Ref: tickets.event_id > events.id

Ref: participants.user_id > users.id
Ref: participants.event_id > events.id
Ref: participants.ticket_id > tickets.id

Ref: transactions.participant_id > participants.id

Ref: settlements.organizer_id > organizers.id

Ref: settlement_items.settlement_id > settlements.id
Ref: settlement_items.transaction_id > transactions.id

Ref: refunds.transaction_id > transactions.id

Ref: support_tickets.user_id > users.id

Ref: event_checkins.participant_id > participants.id
```
