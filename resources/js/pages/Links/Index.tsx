import { Form, Head, Link, usePage } from "@inertiajs/react"

interface ShortLink {
  id: number
  slug: string
  url: string
  clicks: number
  created_at: string
}

interface Props {
  links: ShortLink[]
}

export default function Index({ links }: Props) {
  const { toast } = usePage().flash

  return (
    <>
      <Head title="Shorten a link" />

      <main className="mx-auto flex max-w-2xl flex-col gap-8 p-6">
        <h1 className="text-2xl font-semibold">Shorten a link</h1>

        {typeof toast === "string" && (
          <p role="status" className="rounded bg-green-50 p-3 text-green-800">
            {toast}
          </p>
        )}

        <Form action="/links" method="post" resetOnSuccess className="flex flex-col gap-2">
          {({ errors, processing }) => (
            <>
              <div className="flex gap-2">
                <input
                  type="url"
                  name="url"
                  placeholder="https://example.com/a/long/path"
                  required
                  className="grow rounded border px-3 py-2"
                />
                <button
                  type="submit"
                  disabled={processing}
                  className="rounded bg-black px-4 py-2 text-white disabled:opacity-50"
                >
                  {processing ? "Shortening..." : "Shorten"}
                </button>
              </div>
              {errors.url && <p className="text-sm text-red-600">{errors.url}</p>}
            </>
          )}
        </Form>

        {links.length === 0 ? (
          <p className="text-gray-500">No links yet.</p>
        ) : (
          <ul className="flex flex-col divide-y">
            {links.map((link) => (
              <li key={link.id} className="flex flex-col py-3">
                <a href={`/s/${link.slug}`} className="font-mono">
                  /s/{link.slug}
                </a>
                <span className="truncate text-sm text-gray-500">{link.url}</span>
                <Link href={`/links/${link.slug}`} className="text-sm text-blue-600 hover:underline">
                  {link.clicks} clicks · stats
                </Link>
              </li>
            ))}
          </ul>
        )}
      </main>
    </>
  )
}
