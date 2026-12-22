/** Keep a loading skeleton visible briefly so fast responses don't flash. */
export async function withMinDuration<T>(task: Promise<T>, ms = 320): Promise<T> {
  const started = Date.now()
  try {
    return await task
  } finally {
    const remaining = ms - (Date.now() - started)
    if (remaining > 0) {
      await new Promise<void>((resolve) => window.setTimeout(resolve, remaining))
    }
  }
}
