import { useState, useEffect, useMemo, useRef, useCallback } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import {
  Search,
  Star,
  Clock,
  MapPin,
  SlidersHorizontal,
  X,
  ArrowRight,
  Loader2,
} from 'lucide-react'
import { Button } from '@/components/ui'
import * as eventService from '@/services/events'
import * as categoryService from '@/services/categories'
import * as ticketService from '@/services/tickets'
import { eventToWorkshop, type Workshop, type Category } from '@/types'

const difficultyLabels: Record<string, string> = {
  beginner: 'Beginner',
  intermediate: 'Intermediate',
  advanced: 'Advanced',
}

const sortOptions = [
  { value: 'relevance', label: 'Relevance' },
  { value: 'price-low', label: 'Price: Low to High' },
  { value: 'price-high', label: 'Price: High to Low' },
  { value: 'rating', label: 'Highest Rated' },
  { value: 'newest', label: 'Newest' },
]

const PAGE_SIZE = 12

function WorkshopCard({ workshop }: { workshop: Workshop }) {
  const spotsLeft = workshop.capacity - workshop.registeredCount
  return (
    <Link
      to={`/workshop/${workshop.uuid}`}
      className="group bg-white rounded-xl border border-border-light overflow-hidden hover:shadow-lg hover:border-border-default transition-all duration-300"
    >
      <div className="aspect-[4/3] overflow-hidden relative">
        <img
          src={workshop.images[0]}
          alt={workshop.title}
          className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
        />
        <div className="absolute top-3 left-3 flex items-center gap-2">
          <span className="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-white/90 backdrop-blur-sm text-primary-700">
            {workshop.category}
          </span>
          <span className="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium bg-white/90 backdrop-blur-sm text-text-secondary capitalize">
            {difficultyLabels[workshop.difficultyLevel]}
          </span>
        </div>
        {spotsLeft <= 3 && spotsLeft > 0 && (
          <span className="absolute top-3 right-3 inline-flex items-center px-2 py-1 rounded-full text-xs font-semibold bg-danger-500 text-white">
            {spotsLeft} spots left
          </span>
        )}
      </div>
      <div className="p-4">
        <h3 className="font-semibold text-text-primary group-hover:text-primary-600 transition-colors line-clamp-2 mb-2">
          {workshop.title}
        </h3>
        <p className="text-sm text-text-secondary line-clamp-2 mb-3">
          {workshop.shortDescription}
        </p>
        <div className="flex items-center gap-2 mb-3">
          <img
            src={workshop.organizerAvatar}
            alt={workshop.organizerName}
            className="w-5 h-5 rounded-full object-cover"
          />
          <span className="text-xs text-text-tertiary">{workshop.organizerName}</span>
        </div>
        <div className="flex items-center gap-3 text-xs text-text-tertiary mb-3">
          <span className="flex items-center gap-1">
            <Clock className="w-3.5 h-3.5" />
            {workshop.date}
          </span>
          <span className="flex items-center gap-1">
            <MapPin className="w-3.5 h-3.5" />
            {workshop.location.split(',')[0]}
          </span>
        </div>
        <div className="flex items-center justify-between pt-3 border-t border-border-light">
          <div className="flex items-center gap-1">
            <Star className="w-4 h-4 text-amber-400 fill-amber-400" />
            <span className="text-sm font-medium text-text-primary">
              {workshop.rating}
            </span>
            <span className="text-xs text-text-tertiary">
              ({workshop.reviewCount})
            </span>
          </div>
          <span className="text-sm font-bold text-primary-600">
            {workshop.price === 0 ? 'Free' : `Rp ${workshop.price.toLocaleString('id-ID')}`}
          </span>
        </div>
      </div>
    </Link>
  )
}

async function enrichPrices(events: { uuid: string }[], ws: Workshop[]) {
  const promises = events.map(async (ev, i) => {
    try {
      const tRes = await ticketService.listEventTickets(ev.uuid, { page: 1, page_size: 20 })
      if (tRes.items.length > 0) {
        ws[i].price = Math.min(...tRes.items.map((t) => t.price))
      }
    } catch { /* ignore */ }
  })
  await Promise.all(promises)
}

export default function ExplorePage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [searchQuery, setSearchQuery] = useState(searchParams.get('q') || '')
  const [activeCategory, setActiveCategory] = useState(
    searchParams.get('category') || 'all'
  )
  const [sortBy, setSortBy] = useState('relevance')
  const [showFilters, setShowFilters] = useState(false)
  const [workshops, setWorkshops] = useState<Workshop[]>([])
  const [categories, setCategories] = useState<Category[]>([])
  const [loading, setLoading] = useState(true)
  const [page, setPage] = useState(1)
  const [hasMore, setHasMore] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const sentinelRef = useRef<HTMLDivElement>(null)
  const categoryUuidRef = useRef<string | undefined>()

  async function fetchPage(p: number, categoryUuid?: string, append = false) {
    if (append) setLoadingMore(true)
    else setLoading(true)

    try {
      const filters: { visibility: string; page: number; page_size: number; category_uuid?: string } = {
        visibility: 'published',
        page: p,
        page_size: PAGE_SIZE,
      }
      if (categoryUuid) filters.category_uuid = categoryUuid
      const res = await eventService.listEvents(filters)
      const ws = res.items.map(eventToWorkshop)
      await enrichPrices(res.items, ws)

      setWorkshops((prev) => (append ? [...prev, ...ws] : ws))
      setHasMore(res.items.length === PAGE_SIZE)
      setPage(p)
    } catch { /* ignore */ }

    if (append) setLoadingMore(false)
    else setLoading(false)
  }

  function resetAndFetch(categoryUuid?: string) {
    categoryUuidRef.current = categoryUuid
    setWorkshops([])
    setPage(1)
    setHasMore(true)
    fetchPage(1, categoryUuid)
  }

  useEffect(() => {
    categoryService.listCategories({ page: 1, page_size: 50 }).then((res) => {
      const cats = res.items.map((c) => ({
        id: c.uuid,
        name: c.category_name,
        slug: c.category_name.toLowerCase().replace(/\s+/g, '-'),
        icon: '',
        workshopCount: 0,
      }))
      setCategories(cats)
      const urlCategory = searchParams.get('category')
      if (urlCategory && urlCategory !== 'all') {
        const cat = cats.find((c) => c.slug === urlCategory)
        if (cat) resetAndFetch(cat.id)
        else resetAndFetch()
      } else {
        resetAndFetch()
      }
    }).catch(() => {
      resetAndFetch()
    })
  }, [])

  // Infinite scroll observer
  useEffect(() => {
    if (!hasMore || loadingMore) return
    const el = sentinelRef.current
    if (!el) return

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0].isIntersecting) {
          const next = page + 1
          fetchPage(next, categoryUuidRef.current, true)
        }
      },
      { rootMargin: '400px' },
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [hasMore, loadingMore, page])

  const isSearching = searchQuery.length > 0

  const filteredWorkshops = useMemo(() => {
    let result = [...workshops]

    if (searchQuery) {
      const q = searchQuery.toLowerCase()
      result = result.filter(
        (w) =>
          w.title.toLowerCase().includes(q) ||
          w.shortDescription.toLowerCase().includes(q) ||
          w.category.toLowerCase().includes(q) ||
          w.tags.some((t) => t.toLowerCase().includes(q))
      )
    }

    switch (sortBy) {
      case 'price-low':
        result.sort((a, b) => a.price - b.price)
        break
      case 'price-high':
        result.sort((a, b) => b.price - a.price)
        break
      case 'rating':
        result.sort((a, b) => b.rating - a.rating)
        break
      case 'newest':
        result.sort((a, b) => new Date(b.date).getTime() - new Date(a.date).getTime())
        break
    }

    return result
  }, [searchQuery, sortBy, workshops])

  const displayedWorkshops = isSearching ? filteredWorkshops : workshops

  const featuredWorkshop = workshops[0]

  function handleSearch(e: React.FormEvent) {
    e.preventDefault()
    setSearchParams((prev) => {
      if (searchQuery) prev.set('q', searchQuery)
      else prev.delete('q')
      return prev
    })
  }

  const handleCategoryChange = useCallback((slug: string) => {
    setActiveCategory(slug)
    setSearchParams((prev) => {
      if (slug === 'all') prev.delete('category')
      else prev.set('category', slug)
      return prev
    })
    const cat = slug !== 'all' ? categories.find((c) => c.slug === slug) : undefined
    resetAndFetch(cat?.id)
  }, [categories])

  function clearSearch() {
    setSearchQuery('')
    setSearchParams((prev) => {
      prev.delete('q')
      return prev
    })
  }

  if (loading && workshops.length === 0) {
    return (
      <div className="min-h-screen bg-surface-50">
        <div className="flex items-center justify-center min-h-[60vh]">
          <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-surface-50">
      {/* Search Bar */}
      <div className="bg-white border-b border-border-light sticky top-0 z-30">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3">
          <form onSubmit={handleSearch} className="relative">
            <Search className="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-text-tertiary" />
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search workshops, topics, or locations..."
              className="w-full pl-12 pr-12 py-3 rounded-xl bg-surface-50 border border-border-light text-sm text-text-primary placeholder:text-text-tertiary focus:outline-none focus:border-primary-400 focus:ring-2 focus:ring-primary-100 transition-all"
            />
            {searchQuery && (
              <button
                type="button"
                onClick={clearSearch}
                className="absolute right-4 top-1/2 -translate-y-1/2 text-text-tertiary hover:text-text-secondary"
              >
                <X className="w-5 h-5" />
              </button>
            )}
          </form>
        </div>
      </div>

      {/* Category Chips */}
      <div className="bg-white border-b border-border-light">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center gap-2 py-3 overflow-x-auto scrollbar-hide">
            <button
              onClick={() => handleCategoryChange('all')}
              className={`shrink-0 px-4 py-2 rounded-full text-sm font-medium transition-colors ${
                activeCategory === 'all'
                  ? 'bg-primary-600 text-white'
                  : 'bg-surface-50 text-text-secondary hover:bg-surface-100'
              }`}
            >
              All
            </button>
            {categories.map((cat) => (
              <button
                key={cat.id}
                onClick={() => handleCategoryChange(cat.slug)}
                className={`shrink-0 px-4 py-2 rounded-full text-sm font-medium transition-colors ${
                  activeCategory === cat.slug
                    ? 'bg-primary-600 text-white'
                    : 'bg-surface-50 text-text-secondary hover:bg-surface-100'
                }`}
              >
                <span className="mr-1.5">{cat.icon}</span>
                {cat.name}
              </button>
            ))}
          </div>
        </div>
      </div>

      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        {/* Header row */}
        <div className="flex items-center justify-between mb-6">
          <p className="text-sm text-text-secondary">
            <span className="font-medium text-text-primary">{displayedWorkshops.length}</span>{' '}
            workshops{!isSearching && hasMore ? '+' : ''}
          </p>
          <div className="flex items-center gap-3">
            <button
              onClick={() => setShowFilters(!showFilters)}
              className="sm:hidden flex items-center gap-1.5 px-3 py-2 rounded-lg border border-border-light text-sm text-text-secondary hover:bg-surface-50"
            >
              <SlidersHorizontal className="w-4 h-4" />
              Sort
            </button>
            <select
              value={sortBy}
              onChange={(e) => setSortBy(e.target.value)}
              className="hidden sm:block px-3 py-2 rounded-lg border border-border-light text-sm text-text-secondary bg-white focus:outline-none focus:border-primary-400"
            >
              {sortOptions.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          </div>
        </div>

        {/* Featured banner (only when not searching and first workshop exists) */}
        {!isSearching && featuredWorkshop && (
          <section className="mb-8">
            <Link
              to={`/workshop/${featuredWorkshop.uuid}`}
              className="group block relative rounded-2xl overflow-hidden aspect-[21/9] sm:aspect-[3/1]"
            >
              <img
                src={featuredWorkshop.images[0]}
                alt={featuredWorkshop.title}
                className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-700"
              />
              <div className="absolute inset-0 bg-gradient-to-r from-primary-900/80 via-primary-900/50 to-transparent" />
              <div className="absolute inset-0 flex items-center p-6 sm:p-10">
                <div className="max-w-lg">
                  <span className="inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold bg-white/20 backdrop-blur-sm text-white mb-3">
                    Featured Workshop
                  </span>
                  <h2 className="text-xl sm:text-3xl lg:text-4xl font-bold text-white mb-2 leading-tight">
                    {featuredWorkshop.title}
                  </h2>
                  <p className="text-sm sm:text-base text-white/80 mb-4 line-clamp-2">
                    {featuredWorkshop.shortDescription}
                  </p>
                  <div className="flex items-center gap-4">
                    <Button
                      size="sm"
                      className="bg-white text-primary-600 hover:bg-white/90"
                    >
                      Book Now
                      <ArrowRight className="w-4 h-4" />
                    </Button>
                    <span className="text-white font-bold text-lg">
                      {featuredWorkshop.price === 0 ? 'Free' : `Rp ${featuredWorkshop.price.toLocaleString('id-ID')}`}
                    </span>
                  </div>
                </div>
              </div>
            </Link>
          </section>
        )}

        {/* Workshop grid */}
        {displayedWorkshops.length > 0 ? (
          <>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
              {displayedWorkshops.map((workshop) => (
                <WorkshopCard key={workshop.uuid} workshop={workshop} />
              ))}
            </div>

            {/* Infinite scroll sentinel */}
            {!isSearching && (
              <div ref={sentinelRef} className="flex items-center justify-center py-10">
                {loadingMore && (
                  <Loader2 className="w-6 h-6 text-primary-500 animate-spin" />
                )}
                {!hasMore && workshops.length > 0 && (
                  <p className="text-sm text-text-tertiary">No more workshops</p>
                )}
              </div>
            )}
          </>
        ) : (
          <div className="text-center py-20">
            <Search className="w-12 h-12 text-text-tertiary mx-auto mb-4" />
            <h3 className="text-lg font-semibold text-text-primary mb-2">
              No workshops found
            </h3>
            <p className="text-sm text-text-secondary mb-6">
              {isSearching
                ? 'Try adjusting your search or browse categories above'
                : 'Try selecting a different category'}
            </p>
            <Button
              variant="secondary"
              onClick={isSearching ? clearSearch : () => handleCategoryChange('all')}
            >
              {isSearching ? 'Clear Search' : 'View All Workshops'}
            </Button>
          </div>
        )}
      </div>

      {/* CTA */}
      {!isSearching && workshops.length > 0 && (
        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pb-12">
          <div className="bg-gradient-to-r from-primary-600 to-primary-700 rounded-2xl p-8 sm:p-12 text-center">
            <h2 className="text-2xl sm:text-3xl font-bold text-white mb-3">
              Ready to share your expertise?
            </h2>
            <p className="text-white/70 mb-6 max-w-lg mx-auto">
              Become a Workshopin organizer and reach thousands of creative learners in your community.
            </p>
            <div className="flex flex-col sm:flex-row items-center justify-center gap-3">
              <Button
                variant="secondary"
                size="lg"
                className="bg-white text-primary-600 hover:bg-white/90"
              >
                Start as Organizer
                <ArrowRight className="w-4 h-4" />
              </Button>
            </div>
          </div>
        </section>
      )}
    </div>
  )
}
