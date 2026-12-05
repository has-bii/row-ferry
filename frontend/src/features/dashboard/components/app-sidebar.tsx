import {
	IconDatabase,
	IconDatabaseFilled,
	IconFolders,
	IconFoldersFilled,
	IconHome,
	IconHomeFilled,
	IconUser,
	IconUserFilled,
} from "@tabler/icons-react"
import { useSuspenseQuery } from "@tanstack/react-query"
import { createLink, useMatchRoute } from "@tanstack/react-router"
import { Logo } from "@/components/logo"
import {
	Sidebar,
	SidebarContent,
	SidebarFooter,
	SidebarGroup,
	SidebarHeader,
	SidebarMenu,
	SidebarMenuButton,
	SidebarMenuItem,
} from "@/components/primitives/sidebar"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import { UserMenu } from "./user-menu"

const SidebarMenuLink = createLink(SidebarMenuButton)

export function AppSidebar() {
	const { data: user } = useSuspenseQuery(meQueryOptions())
	const matchRoute = useMatchRoute()

	return (
		<Sidebar>
			<SidebarHeader>
				<Logo />
			</SidebarHeader>
			<SidebarContent>
				<nav aria-label="Main">
					<SidebarGroup>
						<SidebarMenu>
							<SidebarMenuItem>
								<SidebarMenuLink
									to="/"
									icon={IconHome}
									activeIcon={IconHomeFilled}
									isActive={Boolean(matchRoute({ to: "/" }))}
								>
									Dashboard
								</SidebarMenuLink>
							</SidebarMenuItem>
							<SidebarMenuItem>
								<SidebarMenuLink
									to="/projects"
									icon={IconFolders}
									activeIcon={IconFoldersFilled}
									isActive={Boolean(matchRoute({ to: "/projects", fuzzy: true }))}
								>
									Projects
								</SidebarMenuLink>
							</SidebarMenuItem>
							<SidebarMenuItem>
								<SidebarMenuLink
									to="/connections"
									icon={IconDatabase}
									activeIcon={IconDatabaseFilled}
									isActive={Boolean(matchRoute({ to: "/connections", fuzzy: true }))}
								>
									Connections
								</SidebarMenuLink>
							</SidebarMenuItem>
							{user.role === "admin" && (
								<SidebarMenuItem>
									<SidebarMenuLink
										to="/users"
										icon={IconUser}
										activeIcon={IconUserFilled}
										isActive={Boolean(matchRoute({ to: "/users", fuzzy: true }))}
									>
										Users
									</SidebarMenuLink>
								</SidebarMenuItem>
							)}
						</SidebarMenu>
					</SidebarGroup>
				</nav>
			</SidebarContent>
			<SidebarFooter>
				<UserMenu user={user} />
			</SidebarFooter>
		</Sidebar>
	)
}
