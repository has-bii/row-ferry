import { IconLogout, IconSelector, IconSettings } from "@tabler/icons-react"
import { useSuspenseQuery } from "@tanstack/react-query"
import { Badge } from "@/components/primitives/badge"
import {
	Menu,
	MenuContent,
	MenuItem,
	MenuSeparator,
	MenuTrigger,
} from "@/components/primitives/menu"
import { sidebarMenuButtonVariants } from "@/components/primitives/sidebar"
import { useSignOutMutation } from "@/features/auth/hooks/sign-out.mutation"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import { cn } from "@/lib/cn"

const roleLabels = { admin: "Admin", member: "Member" } as const

function initialsOf(name: string) {
	return name
		.split(/\s+/)
		.filter(Boolean)
		.slice(0, 2)
		.map((word) => word[0]?.toUpperCase())
		.join("")
}

export function UserMenu() {
	const { data: user } = useSuspenseQuery(meQueryOptions())
	const signOut = useSignOutMutation()

	return (
		<Menu>
			<MenuTrigger className={cn(sidebarMenuButtonVariants({ size: "lg" }), "text-foreground")}>
				<span
					aria-hidden="true"
					className="flex size-8 shrink-0 items-center justify-center rounded-md bg-primary/20 text-xs font-semibold text-foreground-strong"
				>
					{initialsOf(user.name)}
				</span>
				<span className="flex min-w-0 flex-1 flex-col">
					<span className="flex min-w-0 items-center gap-1.5">
						<span className="truncate font-medium text-foreground-strong">{user.name}</span>
						<Badge tone="neutral" className="shrink-0">
							{roleLabels[user.role]}
						</Badge>
					</span>
					<span className="truncate text-xs text-muted-foreground">{user.email}</span>
				</span>
				<IconSelector
					size={16}
					stroke={2.25}
					aria-hidden
					className="shrink-0 text-muted-foreground"
				/>
			</MenuTrigger>
			<MenuContent side="right" align="end" sideOffset={8}>
				<MenuItem
					value="settings"
					render={<a href="/settings" />}
					icon={<IconSettings size={16} stroke={2.25} aria-hidden />}
				>
					Settings
				</MenuItem>
				<MenuSeparator />
				<MenuItem
					value="sign-out"
					tone="destructive"
					icon={<IconLogout size={16} stroke={2.25} aria-hidden />}
					onSelect={() => signOut.mutate()}
				>
					Sign out
				</MenuItem>
			</MenuContent>
		</Menu>
	)
}
