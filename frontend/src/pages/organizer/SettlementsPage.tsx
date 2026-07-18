import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import {
  DollarSign,
  Clock,
  Pencil,
  CreditCard,
  TrendingUp,
} from 'lucide-react'
import { Button, StatusBadge } from '@/components/ui'
import * as settlementService from '@/services/settlements'
import * as bankService from '@/services/banks'
import * as organizerService from '@/services/organizers'
import type { Settlement } from '@/types/settlement'
import type { OrganizerBankAccount } from '@/types/organizer'
import type { Bank } from '@/types/bank'

interface SettlementData {
  id: string
  workshopId: string
  workshopTitle: string
  grossRevenue: number
  platformFee: number
  netPayout: number
  status: string
  requestedAt: string
  completedAt: string | null
}

interface PayoutHistoryData {
  id: string
  date: string
  workshop: string
  amount: number
  status: string
}

interface BankAccountData {
  id: string
  bankName: string
  accountNumber: string
  isDefault: boolean
}

function mapSettlements(settlements: Settlement[]): SettlementData[] {
  return settlements.map((s) => ({
    id: s.uuid,
    workshopId: s.event_uuid || s.uuid,
    workshopTitle: s.organizer_name || 'Settlement',
    grossRevenue: s.amount,
    platformFee: Math.round(s.amount * 0.1),
    netPayout: s.amount - Math.round(s.amount * 0.1),
    status: s.settlement_status,
    requestedAt: s.requested_at ? new Date(s.requested_at).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' }) : '',
    completedAt: s.settled_at || null,
  }))
}

function mapPayoutHistory(settlements: Settlement[]): PayoutHistoryData[] {
  return settlements
    .filter((s) => s.settlement_status === 'completed')
    .map((s) => ({
      id: s.uuid,
      date: s.settled_at ? new Date(s.settled_at).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' }) : '',
      workshop: s.organizer_name || 'Settlement',
      amount: s.amount,
      status: 'completed',
    }))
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
    isDefault: idx === 0,
  }))
}

export default function SettlementsPage() {
  const [settlements, setSettlements] = useState<SettlementData[]>([])
  const [payoutHistory, setPayoutHistory] = useState<PayoutHistoryData[]>([])
  const [bankAccounts, setBankAccounts] = useState<BankAccountData[]>([])

  useEffect(() => {
    Promise.all([
      settlementService.listSettlements({ page: 1, page_size: 50 }),
      bankService.listBanks(),
      organizerService.getOrganizerMe(),
    ])
      .then(([settlementRes, banks, organizer]) => {
        const rawSettlements = settlementRes.items
        setSettlements(mapSettlements(rawSettlements))
        setPayoutHistory(mapPayoutHistory(rawSettlements))
        setBankAccounts(mapBankAccounts(organizer.bank_accounts, banks))
      })
      .catch(() => {})
  }, [])

  const totalEarnings = settlements.reduce((sum, s) => sum + s.grossRevenue, 0)
  const pendingPayout = settlements
    .filter((s) => s.status === 'pending')
    .reduce((sum, s) => sum + s.netPayout, 0)
  const lastPayout = payoutHistory[0]?.amount ?? 0

  return (
    <div>
      {/* Page Header */}
      <div className="mb-6">
        <h1 className="text-xl sm:text-2xl font-bold text-text-primary">Settlements</h1>
        <p className="text-sm text-text-secondary mt-0.5">
          Manage your earnings and payout requests
        </p>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-8">
        <div className="bg-white rounded-xl border border-border-light p-5">
          <div className="flex items-center gap-3 mb-3">
            <div className="w-10 h-10 rounded-lg bg-primary-50 flex items-center justify-center">
              <TrendingUp className="w-5 h-5 text-primary-500" />
            </div>
            <p className="text-xs font-medium text-text-tertiary uppercase tracking-wide">Total Earnings</p>
          </div>
          <p className="text-2xl font-bold text-text-primary">Rp {totalEarnings.toLocaleString('id-ID')}</p>
        </div>
        <div className="bg-white rounded-xl border border-border-light p-5">
          <div className="flex items-center gap-3 mb-3">
            <div className="w-10 h-10 rounded-lg bg-warning-50 flex items-center justify-center">
              <Clock className="w-5 h-5 text-warning-500" />
            </div>
            <p className="text-xs font-medium text-text-tertiary uppercase tracking-wide">Pending Payout</p>
          </div>
          <p className="text-2xl font-bold text-text-primary">${pendingPayout.toLocaleString()}.00</p>
        </div>
        <div className="bg-white rounded-xl border border-border-light p-5">
          <div className="flex items-center gap-3 mb-3">
            <div className="w-10 h-10 rounded-lg bg-success-50 flex items-center justify-center">
              <DollarSign className="w-5 h-5 text-success-500" />
            </div>
            <p className="text-xs font-medium text-text-tertiary uppercase tracking-wide">Last Payout</p>
          </div>
          <p className="text-2xl font-bold text-text-primary">${lastPayout.toLocaleString()}.00</p>
        </div>
      </div>

      {/* Pending Settlements */}
      <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6 mb-6">
        <div className="flex items-center justify-between mb-5">
          <h2 className="text-base font-semibold text-text-primary">Pending Settlements</h2>
          <Button variant="ghost" size="sm" className="text-warning-600 hover:text-warning-700 hover:bg-warning-50">
            View All
          </Button>
        </div>
        <div className="space-y-3">
          {settlements
            .filter((s) => s.status === 'pending')
            .map((settlement) => (
              <div
                key={settlement.id}
                className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-4 rounded-lg border border-border-light hover:border-border-default transition-colors"
              >
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-semibold text-text-primary">{settlement.workshopTitle}</p>
                  <p className="text-xs text-text-secondary mt-0.5">
                    Requested {settlement.requestedAt}
                  </p>
                </div>
                <div className="flex items-center gap-3">
                  <p className="text-lg font-bold text-text-primary">
                    ${settlement.netPayout.toLocaleString()}.00
                  </p>
                  <Link to={`/organizer/settlements/request/${settlement.workshopId}`}>
                    <Button size="sm">Settle</Button>
                  </Link>
                </div>
              </div>
            ))}
          {settlements.filter((s) => s.status === 'pending').length === 0 && (
            <p className="text-sm text-text-secondary text-center py-6">
              No pending settlements
            </p>
          )}
        </div>
      </div>

      {/* Bank Accounts */}
      <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6 mb-6">
        <div className="flex items-center justify-between mb-5">
          <h2 className="text-base font-semibold text-text-primary">Bank Accounts</h2>
          <Button variant="secondary" size="sm">Add Account</Button>
        </div>
        <div className="space-y-3">
          {bankAccounts.map((account) => (
            <div
              key={account.id}
              className="flex items-center justify-between p-4 rounded-lg border border-border-light"
            >
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-lg bg-primary-50 flex items-center justify-center">
                  <CreditCard className="w-5 h-5 text-primary-500" />
                </div>
                <div>
                  <p className="text-sm font-medium text-text-primary">{account.bankName}</p>
                  <p className="text-xs text-text-secondary">{account.accountNumber}</p>
                </div>
              </div>
              <div className="flex items-center gap-2">
                {account.isDefault && (
                  <span className="text-[10px] font-semibold text-primary-600 bg-primary-50 px-2 py-0.5 rounded-full">
                    PRIMARY
                  </span>
                )}
                <Button variant="ghost" size="sm">
                  <Pencil className="w-3.5 h-3.5" />
                  Edit
                </Button>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Payout History */}
      <div className="bg-white rounded-xl border border-border-light overflow-hidden">
        <div className="flex items-center justify-between p-5 sm:p-6 pb-0">
          <h2 className="text-base font-semibold text-text-primary">Payout History</h2>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full min-w-[500px]">
            <thead>
              <tr className="border-b border-border-light">
                <th className="text-left px-5 sm:px-6 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">Date</th>
                <th className="text-left px-4 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">Description</th>
                <th className="text-left px-4 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">Amount</th>
                <th className="text-left px-4 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">Status</th>
              </tr>
            </thead>
            <tbody>
              {payoutHistory.map((payout) => (
                <tr key={payout.id} className="border-b border-border-light last:border-0 hover:bg-surface-50/50">
                  <td className="px-5 sm:px-6 py-3.5 text-sm text-text-secondary">{payout.date}</td>
                  <td className="px-4 py-3.5 text-sm text-text-primary font-medium">{payout.workshop}</td>
                  <td className="px-4 py-3.5 text-sm font-semibold text-text-primary">${payout.amount.toLocaleString()}.00</td>
                  <td className="px-4 py-3.5">
                    <StatusBadge status={payout.status as 'pending' | 'completed' | 'processing' | 'held'} size="sm" />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
