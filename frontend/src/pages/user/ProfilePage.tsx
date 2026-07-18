import { useState, useEffect } from 'react'
import { Navigate } from 'react-router-dom'
import { Camera, Lock, Bell, Link2, Shield, User } from 'lucide-react'
import { Button, Input, Card, Toggle } from '@/components/ui'
import { useAuth } from '@/contexts/AuthContext'
import * as userService from '@/services/users'
import type { User as ApiUser } from '@/types/user'

function PersonalInfoTab({ user }: { readonly user: ApiUser }) {
  const [name, setName] = useState(user.name)
  const [email] = useState(user.email)
  const [phone, setPhone] = useState(user.phone ?? '')
  const [saving, setSaving] = useState(false)

  const handleSave = async () => {
    setSaving(true)
    try {
      await userService.updateMe({ name })
    } catch {
      // handle error
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6">
      <Card>
        <h3 className="text-base font-semibold text-text-primary mb-5">
          Basic Information
        </h3>
        <div className="space-y-4">
          <Input
            label="Full Name"
            placeholder="Your name"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          <Input
            label="Email Address"
            type="email"
            placeholder="you@example.com"
            value={email}
            disabled
          />
          <Input
            label="Phone Number"
            type="tel"
            placeholder="+1 (555) 000-0000"
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
          />
        </div>
        <div className="flex justify-end mt-6">
          <Button loading={saving} onClick={handleSave}>Save Changes</Button>
        </div>
      </Card>
    </div>
  )
}

function SecurityTab() {
  return (
    <div className="space-y-6">
      <Card>
        <h3 className="text-base font-semibold text-text-primary mb-1">
          Change Password
        </h3>
        <p className="text-sm text-text-secondary mb-5">
          Update your password to keep your account secure.
        </p>
        <div className="space-y-4 max-w-md">
          <Input
            label="Current Password"
            type="password"
            placeholder="Enter current password"
          />
          <Input
            label="New Password"
            type="password"
            placeholder="Enter new password"
          />
          <Input
            label="Confirm New Password"
            type="password"
            placeholder="Confirm new password"
          />
        </div>
        <div className="flex justify-end mt-6">
          <Button>Change Password</Button>
        </div>
      </Card>

      <Card>
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-lg bg-surface-50 flex items-center justify-center">
              <Shield className="w-5 h-5 text-text-secondary" />
            </div>
            <div>
              <h3 className="text-sm font-semibold text-text-primary">
                Two-Factor Authentication
              </h3>
              <p className="text-xs text-text-secondary">
                Add an extra layer of security to your account
              </p>
            </div>
          </div>
          <Button variant="secondary" size="sm">
            Enable
          </Button>
        </div>
      </Card>
    </div>
  )
}

function AccountPreferencesTab() {
  const [emailNotifs, setEmailNotifs] = useState(true)
  const [newsletter, setNewsletter] = useState(true)
  const [marketing, setMarketing] = useState(false)

  return (
    <div className="space-y-6">
      <Card>
        <h3 className="text-base font-semibold text-text-primary mb-1">
          Notification Preferences
        </h3>
        <p className="text-sm text-text-secondary mb-5">
          Manage how you receive notifications.
        </p>
        <div className="space-y-5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-text-primary">
                Email Notifications
              </p>
              <p className="text-xs text-text-secondary">
                Receive booking confirmations and updates
              </p>
            </div>
            <Toggle checked={emailNotifs} onChange={setEmailNotifs} />
          </div>
          <div className="border-t border-border-light" />
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-text-primary">
                Newsletter
              </p>
              <p className="text-xs text-text-secondary">
                Weekly digest of new workshops and events
              </p>
            </div>
            <Toggle checked={newsletter} onChange={setNewsletter} />
          </div>
          <div className="border-t border-border-light" />
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-text-primary">
                Marketing Emails
              </p>
              <p className="text-xs text-text-secondary">
                Promotional offers and recommendations
              </p>
            </div>
            <Toggle checked={marketing} onChange={setMarketing} />
          </div>
        </div>
      </Card>

      <Card>
        <h3 className="text-base font-semibold text-text-primary mb-1">
          Connected Accounts
        </h3>
        <p className="text-sm text-text-secondary mb-5">
          Manage your linked social accounts.
        </p>
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-surface-50 flex items-center justify-center">
                <svg className="w-5 h-5" viewBox="0 0 24 24">
                  <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 01-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z" />
                  <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
                  <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" />
                  <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" />
                </svg>
              </div>
              <div>
                <p className="text-sm font-medium text-text-primary">Google</p>
                <p className="text-xs text-text-secondary">Connected</p>
              </div>
            </div>
            <Button variant="ghost" size="sm">
              Disconnect
            </Button>
          </div>
          <div className="border-t border-border-light" />
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-surface-50 flex items-center justify-center">
                <Link2 className="w-5 h-5 text-text-secondary" />
              </div>
              <div>
                <p className="text-sm font-medium text-text-primary">Facebook</p>
                <p className="text-xs text-text-secondary">Not connected</p>
              </div>
            </div>
            <Button variant="secondary" size="sm">
              Connect
            </Button>
          </div>
        </div>
      </Card>

      <Card className="border-danger-200">
        <h3 className="text-base font-semibold text-danger-600 mb-1">
          Delete Account
        </h3>
        <p className="text-sm text-text-secondary mb-4">
          Permanently delete your account and all data. This action cannot be undone.
        </p>
        <Button variant="danger" size="sm">
          Delete Account
        </Button>
      </Card>
    </div>
  )
}

const tabs = [
  { label: 'Personal Information', value: 'personal', icon: User },
  { label: 'Security', value: 'security', icon: Lock },
  { label: 'Account Preferences', value: 'preferences', icon: Bell },
]

export default function ProfilePage() {
  const [activeTab, setActiveTab] = useState('personal')
  const { user: authUser, isAuthenticated, isLoading: authLoading } = useAuth()
  const [profile, setProfile] = useState<ApiUser | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    userService
      .getMe()
      .then(setProfile)
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  if (authLoading) {
    return (
      <div className="min-h-screen bg-surface-0 flex items-center justify-center">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  if (!isAuthenticated) return <Navigate to="/login" replace />

  if (loading || !profile) {
    return (
      <div className="min-h-screen bg-surface-50 flex items-center justify-center">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  const displayName = profile.name
  const avatar = profile.avatar || authUser?.avatar
  const joinDate = new Date(profile.created_at).toLocaleDateString('en-US', {
    month: 'long',
    year: 'numeric',
  })

  return (
    <div className="min-h-screen bg-surface-50">
      <div className="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
        {/* Profile Header */}
        <Card className="mb-6">
          <div className="flex flex-col sm:flex-row items-center sm:items-start gap-5">
            <div className="relative shrink-0">
              <img
                src={avatar || `https://ui-avatars.com/api/?name=${encodeURIComponent(displayName)}&background=7c3aed&color=fff`}
                alt={displayName}
                className="w-20 h-20 rounded-full object-cover ring-4 ring-primary-100"
              />
              <button className="absolute bottom-0 right-0 w-7 h-7 rounded-full bg-primary-500 text-white flex items-center justify-center hover:bg-primary-600 transition-colors">
                <Camera className="w-3.5 h-3.5" />
              </button>
            </div>
            <div className="flex-1 text-center sm:text-left">
              <h1 className="text-xl font-bold text-text-primary">{displayName}</h1>
              <p className="text-sm text-text-secondary mt-0.5">
                Community member since {joinDate}
              </p>
              <div className="flex items-center justify-center sm:justify-start gap-2 mt-3">
                <Button variant="secondary" size="sm">
                  Edit Profile
                </Button>
              </div>
            </div>
          </div>
        </Card>

        {/* Tab Navigation */}
        <div className="bg-white rounded-xl border border-border-light overflow-hidden">
          <div className="flex border-b border-border-light">
            {tabs.map((tab) => {
              const Icon = tab.icon
              const isActive = activeTab === tab.value
              return (
                <button
                  key={tab.value}
                  onClick={() => setActiveTab(tab.value)}
                  className={`flex-1 flex items-center justify-center gap-2 px-4 py-3.5 text-sm font-medium transition-colors relative ${
                    isActive
                      ? 'text-primary-600'
                      : 'text-text-secondary hover:text-text-primary'
                  }`}
                >
                  <Icon className="w-4 h-4" />
                  <span className="hidden sm:inline">{tab.label}</span>
                  {isActive && (
                    <span className="absolute bottom-0 left-0 right-0 h-0.5 bg-primary-500 rounded-full" />
                  )}
                </button>
              )
            })}
          </div>

          <div className="p-5 sm:p-6">
            {activeTab === 'personal' && <PersonalInfoTab user={profile} />}
            {activeTab === 'security' && <SecurityTab />}
            {activeTab === 'preferences' && <AccountPreferencesTab />}
          </div>
        </div>
      </div>
    </div>
  )
}
