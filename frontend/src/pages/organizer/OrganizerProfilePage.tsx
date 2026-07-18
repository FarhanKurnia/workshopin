import { useState, useEffect } from 'react'
import { Camera, Lock, Bell, Trash2 } from 'lucide-react'
import { Button, Input, Card, Toggle } from '@/components/ui'
import * as organizerService from '@/services/organizers'
import * as bankService from '@/services/banks'
import * as userService from '@/services/users'
import type { Organizer, OrganizerBankAccount } from '@/types/organizer'
import type { Bank } from '@/types/bank'
import type { User } from '@/types/user'

interface ProfileData {
  name: string
  email: string
  phone: string
  avatar: string
  bio: string
  nationality: string
}

interface BankAccountData {
  id: string
  bankName: string
  accountNumber: string
  accountHolder: string
  isDefault: boolean
}

function mapProfile(user: User, organizer: Organizer | null): ProfileData {
  return {
    name: user.name,
    email: user.email,
    phone: user.phone || '',
    avatar: user.avatar || '',
    bio: organizer?.description || organizer?.organization_name || '',
    nationality: '',
  }
}

function mapBankAccounts(
  organizerAccounts: OrganizerBankAccount[] | undefined,
  _banks: Bank[],
): BankAccountData[] {
  if (!organizerAccounts || organizerAccounts.length === 0) return []
  return organizerAccounts.map((account, idx) => ({
    id: account.uuid,
    bankName: account.bank_name,
    accountNumber: account.bank_account_number,
    accountHolder: account.bank_account_name,
    isDefault: idx === 0,
  }))
}

export default function OrganizerProfilePage() {
  const [eventReminders, setEventReminders] = useState(true)
  const [notifications, setNotifications] = useState(true)
  const [marketing, setMarketing] = useState(false)

  const [profile, setProfile] = useState<ProfileData>({
    name: '',
    email: '',
    phone: '',
    avatar: '',
    bio: '',
    nationality: '',
  })
  const [bankAccounts, setBankAccounts] = useState<BankAccountData[]>([])

  useEffect(() => {
    Promise.all([
      userService.getMe(),
      organizerService.getOrganizerMe(),
      bankService.listBanks(),
    ])
      .then(([user, organizer, banks]) => {
        setProfile(mapProfile(user, organizer))
        setBankAccounts(mapBankAccounts(organizer.bank_accounts, banks))
      })
      .catch(() => {})
  }, [])

  return (
    <div className="max-w-3xl mx-auto">
      {/* Profile Header */}
      <Card className="mb-6">
        <div className="flex flex-col sm:flex-row items-center sm:items-start gap-5">
          <div className="relative shrink-0">
            <img
              src={profile.avatar}
              alt={profile.name}
              className="w-20 h-20 rounded-full object-cover ring-4 ring-primary-100"
            />
            <button className="absolute bottom-0 right-0 w-7 h-7 rounded-full bg-primary-500 text-white flex items-center justify-center hover:bg-primary-600 transition-colors">
              <Camera className="w-3.5 h-3.5" />
            </button>
          </div>
          <div className="flex-1 text-center sm:text-left">
            <h1 className="text-xl font-bold text-text-primary">{profile.name}</h1>
            <p className="text-sm text-text-secondary mt-0.5">{profile.bio}</p>
            <div className="flex items-center justify-center sm:justify-start gap-2 mt-3">
              <Button variant="secondary" size="sm">Change Photo</Button>
              <Button variant="ghost" size="sm">Reset Password</Button>
            </div>
          </div>
        </div>
      </Card>

      {/* Personal Information */}
      <Card className="mb-6">
        <h2 className="text-base font-semibold text-text-primary mb-5">
          Personal Information
        </h2>
        <div className="space-y-4">
          <Input label="Full Name" defaultValue={profile.name} />
          <Input label="Email Address" type="email" defaultValue={profile.email} />
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Input label="Phone Number" defaultValue={profile.phone} />
            <Input label="Nationality" defaultValue={profile.nationality} />
          </div>
        </div>
        <div className="flex justify-end mt-6">
          <Button>Save Changes</Button>
        </div>
      </Card>

      {/* Security */}
      <Card className="mb-6">
        <div className="flex items-center gap-2 mb-5">
          <Lock className="w-5 h-5 text-text-secondary" />
          <h2 className="text-base font-semibold text-text-primary">Security</h2>
        </div>
        <div className="space-y-4 max-w-md">
          <Input label="Current Password" type="password" placeholder="Enter current password" />
          <Input label="New Password" type="password" placeholder="Enter new password" />
          <Input label="Confirm New Password" type="password" placeholder="Confirm new password" />
        </div>
        <div className="flex justify-end mt-6">
          <Button>Change Password</Button>
        </div>
      </Card>

      {/* Settlement Information */}
      <Card className="mb-6">
        <h2 className="text-base font-semibold text-text-primary mb-5">
          Settlement Information
        </h2>
        <div className="space-y-4">
          {bankAccounts.map((account) => (
            <div
              key={account.id}
              className="flex items-center justify-between p-4 rounded-lg border border-border-light"
            >
              <div>
                <p className="text-sm font-medium text-text-primary">{account.bankName}</p>
                <p className="text-xs text-text-secondary">Account ending in {account.accountNumber}</p>
              </div>
              <div className="flex items-center gap-2">
                {account.isDefault && (
                  <span className="text-[10px] font-semibold text-primary-600 bg-primary-50 px-2 py-0.5 rounded-full">
                    PRIMARY
                  </span>
                )}
                <Button variant="ghost" size="sm">Edit</Button>
              </div>
            </div>
          ))}
          <Button variant="secondary" size="sm">Add Bank Account</Button>
        </div>
        <div className="flex justify-end mt-6">
          <Button>Save Changes</Button>
        </div>
      </Card>

      {/* Account Preferences */}
      <Card className="mb-6">
        <div className="flex items-center gap-2 mb-5">
          <Bell className="w-5 h-5 text-text-secondary" />
          <h2 className="text-base font-semibold text-text-primary">Account Preferences</h2>
        </div>
        <div className="space-y-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-text-primary">Event Reminders</p>
              <p className="text-xs text-text-secondary">Get notified before your events</p>
            </div>
            <Toggle checked={eventReminders} onChange={setEventReminders} />
          </div>
          <div className="border-t border-border-light" />
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-text-primary">Notifications</p>
              <p className="text-xs text-text-secondary">Push and email notifications</p>
            </div>
            <Toggle checked={notifications} onChange={setNotifications} />
          </div>
          <div className="border-t border-border-light" />
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-text-primary">Marketing</p>
              <p className="text-xs text-text-secondary">Promotional offers and updates</p>
            </div>
            <Toggle checked={marketing} onChange={setMarketing} />
          </div>
        </div>
      </Card>

      {/* Danger Zone */}
      <div className="flex flex-col sm:flex-row items-center gap-3 pt-4">
        <Button variant="danger" size="sm">
          <Trash2 className="w-4 h-4" />
          Delete Account
        </Button>
        <Button variant="secondary" size="sm">
          Deactivate Account
        </Button>
      </div>
    </div>
  )
}
