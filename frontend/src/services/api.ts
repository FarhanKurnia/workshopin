import type { Workshop, Category, Transaction, Certificate, Settlement, WorkshopFilters } from '@/types'
import { workshops } from '@/data/workshops'
import { categories } from '@/data/categories'
import { transactions } from '@/data/transactions'
import { certificates } from '@/data/certificates'
import { settlements } from '@/data/settlements'

const delay = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

export async function getWorkshops(filters?: WorkshopFilters): Promise<Workshop[]> {
  await delay(300)
  let results = [...workshops]
  if (filters?.category) {
    results = results.filter((w) => w.category === filters.category)
  }
  if (filters?.status) {
    results = results.filter((w) => w.status === filters.status)
  }
  if (filters?.search) {
    const q = filters.search.toLowerCase()
    results = results.filter(
      (w) =>
        w.title.toLowerCase().includes(q) ||
        w.shortDescription.toLowerCase().includes(q) ||
        w.tags.some((t) => t.toLowerCase().includes(q)),
    )
  }
  if (filters?.difficulty) {
    results = results.filter((w) => w.difficultyLevel === filters.difficulty)
  }
  return results
}

export async function getWorkshopById(id: string): Promise<Workshop | undefined> {
  await delay(200)
  return workshops.find((w) => w.id === id)
}

export async function getCategories(): Promise<Category[]> {
  await delay(100)
  return categories
}

export async function getOrganizerWorkshops(organizerId: string): Promise<Workshop[]> {
  await delay(300)
  return workshops.filter((w) => w.organizerId === organizerId)
}

export async function getOrganizerSettlements(organizerId: string): Promise<Settlement[]> {
  await delay(300)
  return settlements.filter((s) => s.organizerId === organizerId)
}

export async function getTransactions(userId: string): Promise<Transaction[]> {
  await delay(300)
  return transactions.filter((t) => t.userId === userId)
}

export async function getCertificates(userId: string): Promise<Certificate[]> {
  await delay(300)
  return certificates.filter((c) => c.userId === userId)
}
