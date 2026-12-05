import "@testing-library/jest-dom/vitest"
import { cleanup } from "@testing-library/react"
import { afterAll, afterEach, beforeAll } from "vitest"
import { server } from "./server"

// jsdom lacks these browser APIs; ui-sdk popups need stubs to render (ui-sdk docs, "Testing in a Framework").
HTMLElement.prototype.showPopover ??= () => {}
HTMLElement.prototype.hidePopover ??= () => {}
Element.prototype.getAnimations ??= () => []
Element.prototype.scrollIntoView ??= () => {}
document.head.append(
	Object.assign(document.createElement("style"), {
		textContent: "[popover] { display: block !important }",
	}),
)

beforeAll(() => server.listen({ onUnhandledFrame: "error" }))
afterEach(() => {
	cleanup()
	server.resetHandlers()
})
afterAll(() => server.close())
