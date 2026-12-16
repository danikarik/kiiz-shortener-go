import { Head, Link } from "@inertiajs/react"

interface ShortLink {
  slug: string
  url: string
  clicks: number
  created_at: string
}

interface Props {
  link: ShortLink
}

export default function Show({ link }: Props) {
  const shortPath = `/s/${link.slug}`

  return (
    <>
      <Head title={`Stats for ${shortPath}`} />

      <main className="mx-auto flex max-w-2xl flex-col gap-6 p-6">
        <Link href="/" className="text-sm text-gray-500 hover:underline">
          ← All links
        </Link>

        <h1 className="font-mono text-2xl font-semibold">{shortPath}</h1>

        <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-3">
          <dt className="text-gray-500">Target</dt>
          <dd className="truncate">
            <a href={link.url} className="hover:underline">
              {link.url}
            </a>
          </dd>

          <dt className="text-gray-500">Created</dt>
          <dd>{new Date(link.created_at).toLocaleString()}</dd>

          <dt className="text-gray-500">Clicks</dt>
          <dd className="text-3xl font-semibold tabular-nums">{link.clicks}</dd>
        </dl>
      </main>
    </>
  )
}
