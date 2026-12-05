import { RouterProvider } from "@tanstack/react-router"
import ReactDOM from "react-dom/client"
import { createQueryClient } from "./lib/query-client"
import { RootProvider } from "./providers/root-provider"
import { getRouter } from "./router"

const queryClient = createQueryClient()
const router = getRouter({ queryClient })

const rootElement = document.getElementById("app")
if (!rootElement) throw new Error("Missing app root")

if (!rootElement.innerHTML) {
	const root = ReactDOM.createRoot(rootElement)
	root.render(
		<RootProvider queryClient={queryClient}>
			<RouterProvider router={router} />
		</RootProvider>,
	)
}
