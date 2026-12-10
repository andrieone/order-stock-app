import type { ApiErrorBody, FieldError, StockShortage } from '@/types/api'

const BASE_URL = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? '/api/v1'

/**
 * Every failed request becomes an ApiError carrying the backend's stable
 * error `code` (e.g. INSUFFICIENT_STOCK), so the UI can react to specific
 * cases instead of parsing messages. Network failures use code NETWORK_ERROR.
 */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly details?: unknown,
  ) {
    super(message)
    this.name = 'ApiError'
  }

  /** Per-field validation problems (code VALIDATION_ERROR), if any. */
  get fieldErrors(): FieldError[] {
    return Array.isArray(this.details) && this.code === 'VALIDATION_ERROR'
      ? (this.details as FieldError[])
      : []
  }

  /** Short lines (code INSUFFICIENT_STOCK), if any. */
  get stockShortages(): StockShortage[] {
    return Array.isArray(this.details) && this.code === 'INSUFFICIENT_STOCK'
      ? (this.details as StockShortage[])
      : []
  }
}

/** Turns any thrown value into a user-facing message. */
export function errorMessage(err: unknown): string {
  if (err instanceof ApiError) return err.message
  if (err instanceof Error) return err.message
  return 'Something went wrong'
}

type Method = 'GET' | 'POST' | 'PATCH'

async function request<T>(method: Method, path: string, body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(BASE_URL + path, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 'NETWORK_ERROR', 'Cannot reach the server. Check that the API is running.')
  }

  const json = await res.json().catch(() => null)

  if (!res.ok) {
    const err = (json as { error?: ApiErrorBody } | null)?.error
    throw new ApiError(
      res.status,
      err?.code ?? 'HTTP_ERROR',
      err?.message ?? `Request failed with status ${res.status}`,
      err?.details,
    )
  }
  return (json as { data: T }).data
}

export const http = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  patch: <T>(path: string, body: unknown) => request<T>('PATCH', path, body),
}
