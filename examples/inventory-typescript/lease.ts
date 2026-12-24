type LeaseClient = {
  ensureLease(): Promise<unknown>
  maintainLease(options: { signal: AbortSignal }): Promise<unknown>
  release(): Promise<unknown>
  close(): void | Promise<void>
}

export async function withLease(client: LeaseClient, serve: (failure: AbortSignal) => Promise<void>) {
  try {
    await client.ensureLease()
    const stop = new AbortController()
    const failure = new AbortController()
    try {
      const stopped = () => { if (!stop.signal.aborted) failure.abort() }
      const renewal = client.maintainLease({ signal: stop.signal }).then(stopped, stopped)
      try {
        await serve(failure.signal)
        failure.signal.throwIfAborted()
      } finally {
        stop.abort()
        await renewal
      }
    } finally {
      await client.release()
    }
  } finally {
    await client.close()
  }
}
