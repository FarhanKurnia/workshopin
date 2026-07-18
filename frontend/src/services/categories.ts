import { apiGetPaginated, apiPost } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { Category, CreateCategoryRequest, CategoryListParams } from '@/types/category'

export async function listCategories(params?: CategoryListParams): Promise<PaginatedResult<Category>> {
  return apiGetPaginated<Category>(API_ROUTES.CATEGORIES, params, false)
}

export async function createCategory(data: CreateCategoryRequest): Promise<Category> {
  return apiPost<Category>(API_ROUTES.CATEGORIES, data, true)
}
