import { IconLogout, IconSelector, IconUser } from "@tabler/icons-react"
import { Link, useNavigate } from "@tanstack/react-router"
import { Icon } from "@/components/primitives/icon"
import {
	Menu,
	MenuContent,
	MenuItem,
	MenuSeparator,
	MenuTrigger,
} from "@/components/primitives/menu"
import { SidebarMenuButton } from "@/components/primitives/sidebar"
import { useSignOut } from "@/features/auth/api/sign-out"
import type { User } from "@/types/api"

function initialsOf(name: string) {
	return name
		.split(/\s+/)
		.filter(Boolean)
		.slice(0, 2)
		.map((word) => word[0]?.toUpperCase())
		.join("")
}

export function UserMenu({ user }: { user: User }) {
	const navigate = useNavigate()
	const signOut = useSignOut({
		mutationConfig: {
			onSettled: () => navigate({ to: "/sign-in" }),
		},
	})

	return (
		<Menu>
			<MenuTrigger render={<SidebarMenuButton size="lg" />}>
				<span
					aria-hidden="true"
					className="flex size-8 shrink-0 items-center justify-center rounded-md bg-primary/20 text-xs font-semibold text-foreground-strong"
				>
					{initialsOf(user.name) || user.email[0]?.toUpperCase()}
				</span>
				<span className="flex min-w-0 flex-1 flex-col">
					<span title={user.name} className="truncate font-medium text-foreground-strong">
						{user.name}
					</span>
					<span title={user.email} className="truncate text-xs text-muted-foreground">
						{user.email}
					</span>
				</span>
				<Icon icon={IconSelector} className="shrink-0 text-muted-foreground" />
			</MenuTrigger>
			<MenuContent side="right" align="end">
				<MenuItem value="account" render={<Link to="/account" />} icon={<Icon icon={IconUser} />}>
					Account
				</MenuItem>
				<MenuSeparator />
				<MenuItem
					value="sign-out"
					tone="destructive"
					icon={<Icon icon={IconLogout} />}
					onSelect={() => signOut.mutate()}
				>
					Sign out
				</MenuItem>
			</MenuContent>
		</Menu>
	)
}
