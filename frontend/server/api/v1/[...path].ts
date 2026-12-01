export default defineEventHandler((event) => {
  const path = getRouterParam(event, 'path') ?? ''
  return relay(event, path.split('/'))
})
