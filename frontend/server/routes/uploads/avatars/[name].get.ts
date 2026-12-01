export default defineEventHandler(event => relay(event, ['avatars', getRouterParam(event, 'name') ?? '']))
