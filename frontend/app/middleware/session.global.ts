import { canAccessRoute } from '#shared/constants/roles'
import { sessionHeader, SESSION_COOKIE } from '#shared/utils/proxy'

export default defineNuxtRouteMiddleware(async (to) => {
  const path = to.path
  const dashboard = path === '/dashboard' || path.startsWith('/dashboard/')
  const protectedRoute = dashboard || path === '/change-password' || path === '/onboarding'
  if (!protectedRoute && path !== '/login') return

  if (import.meta.server && !sessionHeader(useCookie(SESSION_COOKIE).value ?? undefined)) {
    return protectedRoute ? navigateTo('/login') : undefined
  }
  const { refresh } = useSession()
  const session = await refresh()
  if (!session) return protectedRoute ? navigateTo('/login') : undefined
  const user = session.user
  const landing = user.mustChangePassword ? '/change-password' : !user.isProfileComplete ? '/onboarding' : '/dashboard'
  if (path === '/login' || (dashboard ? landing !== '/dashboard' : path !== landing) || !canAccessRoute(path, user.role)) {
    return navigateTo(landing)
  }
})
