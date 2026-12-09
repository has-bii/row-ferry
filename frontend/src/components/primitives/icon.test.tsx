import { IconCheck } from "@tabler/icons-react"
import { render } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import { Icon } from "@/components/primitives/icon"

describe("Icon", () => {
	it("renders 16px with Tabler's default stroke, hidden from assistive tech", () => {
		const { container } = render(<Icon icon={IconCheck} />)
		const svg = container.querySelector("svg")
		expect(svg?.getAttribute("width")).toBe("16")
		expect(svg?.getAttribute("stroke-width")).toBe("2")
		expect(svg?.getAttribute("aria-hidden")).toBe("true")
	})

	it("accepts a size override", () => {
		const { container } = render(<Icon icon={IconCheck} size={24} />)
		expect(container.querySelector("svg")?.getAttribute("width")).toBe("24")
	})
})
