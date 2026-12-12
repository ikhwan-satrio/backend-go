import { createInertiaApp } from '@inertiajs/react'
import createServer from '@inertiajs/react/server'
import ReactDOMServer from 'react-dom/server'
import { resolvePage } from './pages'

createServer(
  (page) =>
    createInertiaApp({
      page,
      render: ReactDOMServer.renderToString,
      resolve: resolvePage,
      setup: ({ App, props }) => <App {...props} />,
    }),
  { host: '0.0.0.0' },
)
