import { createHashRouter } from 'react-router'
import { routes } from './routes'

// createHashRouter: nginx pada profil frontend tidak punya fallback ke index.html,
// jadi refresh di rute selain / tetap aman (URL berbentuk /#/rekap). Proposal FE bagian E.
export const router = createHashRouter(routes)
