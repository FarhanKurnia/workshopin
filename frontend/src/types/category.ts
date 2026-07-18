import type { PaginationParams } from './api'

export interface Category {
  uuid: string
  id: number
  category_name: string
}

export interface CreateCategoryRequest {
  category_name: string
}

export interface CategoryListParams extends PaginationParams {}
