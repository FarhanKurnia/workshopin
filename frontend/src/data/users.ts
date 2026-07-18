import type { User, OrganizerProfile } from '@/types'

export const users: User[] = [
  {
    id: 'user-1',
    name: 'Alex Thompson',
    email: 'alex@example.com',
    phone: '+1 212-555-0101',
    avatar: 'https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=80&h=80&fit=crop',
    role: 'participant',
    createdAt: '2024-03-15',
  },
  {
    id: 'user-2',
    name: 'Maya Chen',
    email: 'maya@example.com',
    phone: '+1 212-555-0102',
    avatar: 'https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=80&h=80&fit=crop',
    role: 'participant',
    createdAt: '2024-05-20',
  },
  {
    id: 'user-3',
    name: 'James Wilson',
    email: 'james@example.com',
    phone: '+1 212-555-0103',
    avatar: 'https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=80&h=80&fit=crop',
    role: 'participant',
    createdAt: '2024-01-10',
  },
]

export const organizerProfiles: OrganizerProfile[] = [
  {
    id: 'org-1',
    name: "Sarah Mitchell",
    email: 'sarah@ceramics.com',
    phone: '+1 212-555-0201',
    avatar: 'https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=80&h=80&fit=crop',
    role: 'organizer',
    createdAt: '2023-06-15',
    bio: 'Passionate about teaching pottery since 2012. Creating beautiful ceramics and sharing the joy of handmade art.',
    specialties: ['Pottery', 'Ceramics', 'Sculpture'],
    totalWorkshops: 48,
    totalParticipants: 620,
    totalRevenue: 24500,
    bankAccounts: [
      { id: 'ba-1', bankName: 'Bank Central Asia', accountNumber: '****4521', accountHolder: 'Sarah Mitchell', isDefault: true },
    ],
  },
  {
    id: 'org-2',
    name: 'Elena Claymore',
    email: 'elena@studio.com',
    phone: '+1 212-555-0202',
    avatar: 'https://images.unsplash.com/photo-1438761681033-6461ffad8d80?w=80&h=80&fit=crop',
    role: 'organizer',
    createdAt: '2023-08-22',
    bio: 'Community Leader & UX Designer turned creative workshop host. Helping people discover their artistic potential.',
    specialties: ['Painting', 'Calligraphy', 'Digital Art', 'Creative Writing'],
    totalWorkshops: 72,
    totalParticipants: 890,
    totalRevenue: 38200,
    bankAccounts: [
      { id: 'ba-2', bankName: 'Chase Bank', accountNumber: '****8832', accountHolder: 'Elena Claymore', isDefault: true },
    ],
  },
]
