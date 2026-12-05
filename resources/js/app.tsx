import { createInertiaApp } from '@inertiajs/react'
import { resolvePage } from './pages'
import '../css/app.css'

createInertiaApp({
  resolve: resolvePage,
})
