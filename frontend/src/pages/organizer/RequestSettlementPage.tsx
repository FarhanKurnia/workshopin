import { useState, useEffect } from 'react'
import { useParams, Link } from 'react-router-dom'
import {
  ChevronRight,
  CheckCircle2,
  Shield,
  Clock,
  Plus,
  ArrowRight,
} from 'lucide-react'
import { Button, StatusBadge } from '@/components/ui'
import * as eventService from '@/services/events'
import * as settlementService from '@/services/settlements'
import * as bankService from '@/services/banks'
import * as organizerService from '@/services/organizers'
import { eventToWorkshop, type Workshop } from '@/types'
import type { OrganizerBankAccount } from '@/types/organizer'
import type { Bank } from '@/types/bank'

interface BankAccountData {
  id: string
  bankName: string
  accountNumber: string
  accountHolder: string
  isDefault: boolean
}

interface PayoutHistoryData {
  id: string
  date: string
  workshop: string
  amount: number
  status: string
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

function mapPayoutHistory(settlements: { uuid: string; organizer_name?: string; amount: number; settlement_status: string; settled_at?: string }[]): PayoutHistoryData[] {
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

export default function RequestSettlementPage() {
  const { id } = useParams<{ id: string }>()
  const [workshop, setWorkshop] = useState<Workshop | undefined>(undefined)
  const [bankAccounts, setBankAccounts] = useState<BankAccountData[]>([])
  const [payoutHistory, setPayoutHistory] = useState<PayoutHistoryData[]>([])

  useEffect(() => {
    Promise.all([
      eventService.listEvents({ page: 1, page_size: 50 }),
      settlementService.listSettlements({ page: 1, page_size: 50 }),
      bankService.listBanks(),
      organizerService.getOrganizerMe(),
    ])
      .then(([eventRes, settlementRes, banks, organizer]) => {
        const workshops = eventRes.items.map(eventToWorkshop)
        const found = workshops.find((w) => w.id === id)
        setWorkshop(found)

        const rawSettlements = settlementRes.items
        setPayoutHistory(mapPayoutHistory(rawSettlements))
        setBankAccounts(mapBankAccounts(organizer.bank_accounts, banks))
      })
      .catch(() => {})
  }, [id])

  const primaryBank = bankAccounts.find((b) => b.isDefault) ?? bankAccounts[0]

  const grossRevenue = workshop ? workshop.registeredCount * workshop.price : 1450
  const platformFee = Math.round(grossRevenue * 0.1)
  const netPayout = grossRevenue - platformFee

  return (
    <div className="max-w-2xl mx-auto">
      {/* Breadcrumb */}
      <div className="flex items-center gap-1.5 text-sm text-text-tertiary mb-4">
        <Link to="/organizer/settlements" className="hover:text-primary-600 transition-colors">
          Settlements
        </Link>
        <ChevronRight className="w-4 h-4" />
        <span className="text-text-primary">Request</span>
      </div>

      {/* Page Header */}
      <div className="mb-6">
        <h1 className="text-xl sm:text-2xl font-bold text-text-primary mb-1">
          Request Settlement
        </h1>
        {workshop && (
          <div className="flex items-center gap-2 text-sm text-text-secondary">
            <CheckCircle2 className="w-4 h-4 text-primary-500" />
            {workshop.title}
          </div>
        )}
      </div>

      {/* Financial Summary */}
      <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6 mb-6">
        <h2 className="text-base font-semibold text-text-primary mb-5">Financial Summary</h2>
        <div className="space-y-4">
          <div className="flex items-center justify-between py-2">
            <div>
              <p className="text-sm font-medium text-text-primary">Gross Revenue</p>
              <p className="text-xs text-text-secondary">Total sales from {workshop?.registeredCount ?? 24} participants</p>
            </div>
            <p className="text-lg font-bold text-text-primary">Rp {grossRevenue.toLocaleString('id-ID')}</p>
          </div>
          <div className="border-t border-border-light" />
          <div className="flex items-center justify-between py-2">
            <div>
              <p className="text-sm font-medium text-text-primary">Platform Fee</p>
              <p className="text-xs text-text-secondary">Standard service commission</p>
            </div>
            <p className="text-lg font-bold text-danger-500">-Rp {platformFee.toLocaleString('id-ID')}</p>
          </div>
          <div className="border-t border-border-light" />
          <div className="flex items-center justify-between py-2">
            <div>
              <p className="text-sm font-medium text-text-primary">Net Payout</p>
              <p className="text-xs text-text-secondary">Available for withdrawal</p>
            </div>
            <p className="text-xl font-bold text-primary-600">${netPayout.toLocaleString()}.00</p>
          </div>
        </div>
      </div>

      {/* Withdrawal Method */}
      <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6 mb-6">
        <h2 className="text-base font-semibold text-text-primary mb-5">Withdrawal Method</h2>

        {primaryBank && (
          <div className="border-2 border-primary-200 bg-primary-50/30 rounded-xl p-4 mb-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-semibold text-text-primary">{primaryBank.bankName}</p>
                <p className="text-xs text-text-secondary">Account ending in {primaryBank.accountNumber}</p>
              </div>
              <span className="text-[10px] font-semibold text-primary-600 bg-primary-100 px-2 py-0.5 rounded-full">
                PRIMARY ACCOUNT
              </span>
            </div>
          </div>
        )}

        <button className="w-full flex items-center justify-center gap-2 py-2.5 rounded-lg border border-dashed border-border-default text-sm text-text-secondary hover:border-primary-300 hover:text-primary-600 hover:bg-primary-50/30 transition-colors">
          <Plus className="w-4 h-4" />
          Add New Account
        </button>

        <div className="mt-5 pt-4 border-t border-border-light">
          <div className="flex items-center justify-between mb-2">
            <p className="text-sm text-text-secondary">Total Transfer Amount</p>
            <div className="text-right">
              <p className="text-xl font-bold text-text-primary">${netPayout.toLocaleString()}.00</p>
              <p className="text-xs text-text-tertiary">USD</p>
            </div>
          </div>
        </div>

        <div className="space-y-2 mt-4">
          <div className="flex items-center gap-2 text-xs text-text-tertiary">
            <Clock className="w-3.5 h-3.5" />
            Funds arrive within 1-3 business days
          </div>
          <div className="flex items-center gap-2 text-xs text-text-tertiary">
            <Shield className="w-3.5 h-3.5" />
            Secure encrypted bank transfer
          </div>
        </div>

        <div className="mt-6">
          <Link to="/organizer/settlements">
            <Button className="w-full" size="lg">
              Request Settlement
              <ArrowRight className="w-4 h-4" />
            </Button>
          </Link>
        </div>
      </div>

      {/* Recent Payout History */}
      <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-base font-semibold text-text-primary">Recent Payout History</h2>
          <Link to="/organizer/settlements" className="text-sm font-medium text-primary-600 hover:text-primary-700">
            View All
          </Link>
        </div>
        <div className="overflow-x-auto -mx-5 sm:-mx-6">
          <table className="w-full min-w-[420px]">
            <thead>
              <tr className="border-b border-border-light">
                <th className="text-left px-5 sm:px-6 py-2.5 text-xs font-medium text-text-tertiary uppercase">Date</th>
                <th className="text-left px-4 py-2.5 text-xs font-medium text-text-tertiary uppercase">Workshop</th>
                <th className="text-left px-4 py-2.5 text-xs font-medium text-text-tertiary uppercase">Amount</th>
                <th className="text-left px-4 py-2.5 text-xs font-medium text-text-tertiary uppercase">Status</th>
              </tr>
            </thead>
            <tbody>
              {payoutHistory.map((p) => (
                <tr key={p.id} className="border-b border-border-light last:border-0">
                  <td className="px-5 sm:px-6 py-3 text-sm text-text-secondary">{p.date}</td>
                  <td className="px-4 py-3 text-sm text-text-primary">{p.workshop}</td>
                  <td className="px-4 py-3 text-sm font-medium text-text-primary">${p.amount.toLocaleString()}</td>
                  <td className="px-4 py-3">
                    <StatusBadge status={p.status as 'pending' | 'completed' | 'processing' | 'held'} size="sm" />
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
