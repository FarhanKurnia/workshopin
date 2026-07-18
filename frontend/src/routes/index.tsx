import { lazy, Suspense } from 'react'
import { createBrowserRouter } from 'react-router-dom'
import SharedLayout from '@/components/layouts/SharedLayout'
import AuthLayout from '@/components/layouts/AuthLayout'
import DashboardLayout from '@/components/layouts/DashboardLayout'

const LandingPage = lazy(() => import('@/pages/public/LandingPage'))
const LoginPage = lazy(() => import('@/pages/auth/LoginPage'))
const RegisterPage = lazy(() => import('@/pages/auth/RegisterPage'))
const ExplorePage = lazy(() => import('@/pages/user/ExplorePage'))
const WorkshopDetailPage = lazy(() => import('@/pages/user/WorkshopDetailPage'))
const ProfilePage = lazy(() => import('@/pages/user/ProfilePage'))
const CheckoutPage = lazy(() => import('@/pages/user/CheckoutPage'))
const UserMyWorkshopsPage = lazy(() => import('@/pages/user/MyWorkshopsPage'))
const CertificatesPage = lazy(() => import('@/pages/user/CertificatesPage'))

const OrganizerMyWorkshopsPage = lazy(() => import('@/pages/organizer/MyWorkshopsPage'))
const DetailWorkshopPage = lazy(() => import('@/pages/organizer/DetailWorkshopPage'))
const CreateWorkshopPage = lazy(() => import('@/pages/organizer/CreateWorkshopPage'))
const OrganizerProfilePage = lazy(() => import('@/pages/organizer/OrganizerProfilePage'))
const SettlementsPage = lazy(() => import('@/pages/organizer/SettlementsPage'))
const RequestSettlementPage = lazy(() => import('@/pages/organizer/RequestSettlementPage'))

const NotFoundPage = lazy(() => import('@/pages/error/NotFoundPage'))

function PageLoader() {
  return (
    <div className="flex items-center justify-center min-h-[50vh]">
      <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
    </div>
  )
}

function SuspenseWrap({ children }: { readonly children: React.ReactNode }) {
  return <Suspense fallback={<PageLoader />}>{children}</Suspense>
}

export const router = createBrowserRouter([
  {
    element: <SharedLayout />,
    children: [
      {
        path: '/',
        element: <SuspenseWrap><LandingPage /></SuspenseWrap>,
      },
      {
        path: '/explore',
        element: <SuspenseWrap><ExplorePage /></SuspenseWrap>,
      },
      {
        path: '/workshop/:id',
        element: <SuspenseWrap><WorkshopDetailPage /></SuspenseWrap>,
      },
      {
        path: '/profile',
        element: <SuspenseWrap><ProfilePage /></SuspenseWrap>,
      },
      {
        path: '/checkout/:id',
        element: <SuspenseWrap><CheckoutPage /></SuspenseWrap>,
      },
      {
        path: '/my-workshops',
        element: <SuspenseWrap><UserMyWorkshopsPage /></SuspenseWrap>,
      },
      {
        path: '/certificates',
        element: <SuspenseWrap><CertificatesPage /></SuspenseWrap>,
      },
      {
        path: '*',
        element: <SuspenseWrap><NotFoundPage /></SuspenseWrap>,
      },
    ],
  },
  {
    element: <AuthLayout />,
    children: [
      {
        path: '/login',
        element: <SuspenseWrap><LoginPage /></SuspenseWrap>,
      },
      {
        path: '/register',
        element: <SuspenseWrap><RegisterPage /></SuspenseWrap>,
      },
      {
        path: '*',
        element: <SuspenseWrap><NotFoundPage /></SuspenseWrap>,
      },
    ],
  },
  {
    element: <DashboardLayout />,
    children: [
      {
        path: '/organizer/workshops',
        element: <SuspenseWrap><OrganizerMyWorkshopsPage /></SuspenseWrap>,
      },
      {
        path: '/organizer/workshops/create',
        element: <SuspenseWrap><CreateWorkshopPage /></SuspenseWrap>,
      },
      {
        path: '/organizer/workshops/:id',
        element: <SuspenseWrap><DetailWorkshopPage /></SuspenseWrap>,
      },
      {
        path: '/organizer/workshops/:id/edit',
        element: <SuspenseWrap><CreateWorkshopPage /></SuspenseWrap>,
      },
      {
        path: '/organizer/settlements',
        element: <SuspenseWrap><SettlementsPage /></SuspenseWrap>,
      },
      {
        path: '/organizer/settlements/request/:id',
        element: <SuspenseWrap><RequestSettlementPage /></SuspenseWrap>,
      },
      {
        path: '/organizer/profile',
        element: <SuspenseWrap><OrganizerProfilePage /></SuspenseWrap>,
      },
      {
        path: '*',
        element: <SuspenseWrap><NotFoundPage /></SuspenseWrap>,
      },
    ],
  },
])
