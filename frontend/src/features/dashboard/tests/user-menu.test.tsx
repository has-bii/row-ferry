import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "@/test/render-app"
import { apiUrl, envelope, server, signedInUser } from "@/test/server"

const findUserCard = () => screen.findByRole("button", { name: /ada lovelace/i })

describe("user card", () => {
	it("shows the signed-in User's initials, name and email, without the Role", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "member" })))
		renderApp("/")

		const card = within(await findUserCard())
		expect(card.getByText("AL")).toBeInTheDocument()
		expect(card.getByText("Ada Lovelace")).toBeInTheDocument()
		expect(card.queryByText("Member")).not.toBeInTheDocument()
		expect(card.getByText("ada@example.com")).toBeInTheDocument()
	})

	it("is announced as a button that opens a menu", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		renderApp("/")

		expect(await findUserCard()).toHaveAttribute("aria-haspopup", "menu")
	})

	it("replaces the standalone Sign out button", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		renderApp("/")

		await findUserCard()
		expect(screen.queryByRole("button", { name: /sign out/i })).not.toBeInTheDocument()
	})
})

describe("user menu", () => {
	async function openUserMenu() {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		const user = userEvent.setup()
		renderApp("/")
		const card = await findUserCard()
		await user.click(card)
		const menu = await screen.findByRole("menu")
		return { user, card, menu }
	}

	it("opens to the right of the card, aligned to its bottom edge, with Account and Sign out", async () => {
		const { menu } = await openUserMenu()

		expect(menu).toHaveAttribute("data-side", "right")
		expect(menu).toHaveAttribute("data-align", "end")
		expect(within(menu).getByRole("menuitem", { name: "Account" })).toBeInTheDocument()
		expect(within(menu).getByRole("menuitem", { name: "Sign out" })).toBeInTheDocument()
	})

	it("links Account to /account", async () => {
		const { menu } = await openUserMenu()

		expect(within(menu).getByRole("menuitem", { name: "Account" })).toHaveAttribute(
			"href",
			"/account",
		)
	})

	it("closes on Escape and returns focus to the card", async () => {
		const { user, card } = await openUserMenu()

		await user.keyboard("{Escape}")

		await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument())
		expect(card).toHaveFocus()
	})
})
