import { Head } from '@inertiajs/react'

type Props = {
  message: string
}

export default function Home({ message }: Props) {
  return (
    <>
      <Head title="Home" />
      <main className="container">
        <h1>Inertia + React + Vite</h1>
        <p>{message}</p>
      </main>
    </>
  )
}
