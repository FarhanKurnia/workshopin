import { Navigate } from 'react-router-dom'
import {
  Award,
  Share2,
  Download,
  Calendar,
  Building2,
} from 'lucide-react'
import { Button } from '@/components/ui'
import { userCertificates } from '@/data/user'
import { useAuth } from '@/contexts/AuthContext'

export default function CertificatesPage() {
  const { isAuthenticated, isLoading } = useAuth()

  if (isLoading) {
    return (
      <div className="min-h-screen bg-surface-0 flex items-center justify-center">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  if (!isAuthenticated) return <Navigate to="/login" replace />

  return (
    <div className="min-h-screen bg-surface-50">
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-10">
        {/* Page Header */}
        <div className="mb-8">
          <h1 className="text-xl sm:text-2xl font-bold text-text-primary">My Certificates</h1>
          <p className="text-sm text-text-secondary mt-0.5">
            Your earned certificates from completed workshops.
          </p>
        </div>

        {/* Certificate Grid */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
          {userCertificates.map((cert) => (
            <div
              key={cert.id}
              className="bg-white rounded-xl border border-border-light overflow-hidden hover:shadow-md transition-shadow"
            >
              {/* Certificate Preview */}
              <div className="relative h-44 bg-gradient-to-br from-primary-50 via-primary-100/50 to-accent-50 flex items-center justify-center">
                <div className="text-center">
                  <div className="w-14 h-14 rounded-full bg-white/80 flex items-center justify-center mx-auto mb-3 shadow-sm">
                    <Award className="w-7 h-7 text-primary-500" />
                  </div>
                  <p className="text-sm font-bold text-primary-700 px-4 line-clamp-2">{cert.workshopTitle}</p>
                </div>
                <div className="absolute top-3 right-3">
                  <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-semibold bg-success-50 text-success-600">
                    <Award className="w-3 h-3" />
                    Verified
                  </span>
                </div>
              </div>

              {/* Details */}
              <div className="p-4">
                <h3 className="text-sm font-bold text-text-primary mb-2 line-clamp-1">
                  {cert.workshopTitle}
                </h3>
                <div className="space-y-1.5 mb-4">
                  <div className="flex items-center gap-2 text-xs text-text-secondary">
                    <Building2 className="w-3.5 h-3.5 text-text-tertiary" />
                    {cert.issuer}
                  </div>
                  <div className="flex items-center gap-2 text-xs text-text-secondary">
                    <Calendar className="w-3.5 h-3.5 text-text-tertiary" />
                    Completed {cert.completedAt}
                  </div>
                </div>

                <div className="flex items-center gap-2">
                  <Button size="sm" className="flex-1">
                    <Share2 className="w-3.5 h-3.5" />
                    Share
                  </Button>
                  <Button variant="secondary" size="sm" className="flex-1">
                    <Download className="w-3.5 h-3.5" />
                    Download
                  </Button>
                </div>
              </div>
            </div>
          ))}
        </div>

        {userCertificates.length > 6 && (
          <div className="flex justify-center mt-8">
            <Button variant="secondary">Load More Certificates</Button>
          </div>
        )}
      </div>
    </div>
  )
}
