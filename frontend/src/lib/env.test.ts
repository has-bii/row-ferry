import { afterEach, describe, expect, it, vi } from "vitest"

describe("startup env", () => {
	afterEach(() => {
		vi.unstubAllEnvs()
		vi.resetModules()
	})

	it("refuses to start without VITE_API_URL", async () => {
		vi.stubEnv("VITE_API_URL", undefined)
		vi.resetModules()
		await expect(import("@/lib/env")).rejects.toThrow(/VITE_API_URL/)
	})
})
