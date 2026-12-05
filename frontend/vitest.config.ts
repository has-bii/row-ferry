import { fileURLToPath } from "node:url"
import viteReact from "@vitejs/plugin-react"
import { defineConfig } from "vitest/config"

export default defineConfig({
	resolve: {
		tsconfigPaths: true,
		alias: {
			"@tanstack/react-devtools": fileURLToPath(
				new URL("./src/test/devtools-stub.tsx", import.meta.url),
			),
		},
	},
	plugins: [viteReact()],
	test: {
		environment: "jsdom",
		setupFiles: ["./src/test/setup.ts"],
		env: { VITE_API_URL: "http://api.test/api" },
	},
})
