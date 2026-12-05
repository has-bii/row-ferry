import { IconFolders, IconFoldersFilled, IconUser, IconUserFilled } from "@tabler/icons-react"
import { useSuspenseQuery } from "@tanstack/react-query"
import { createLink, useLocation } from "@tanstack/react-router"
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
	const pathname = useLocation({ select: (location) => location.pathname })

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
									icon={IconFolders}
									activeIcon={IconFoldersFilled}
									isActive={pathname === "/"}
								>
									Projects
								</SidebarMenuLink>
							</SidebarMenuItem>
							{user.role === "admin" && (
								<SidebarMenuItem>
									<SidebarMenuButton
										href="/users"
										icon={IconUser}
										activeIcon={IconUserFilled}
										isActive={pathname.startsWith("/users")}
									>
										Users
									</SidebarMenuButton>
								</SidebarMenuItem>
							)}
						</SidebarMenu>
					</SidebarGroup>
				</nav>
			</SidebarContent>
			<SidebarFooter>
				<UserMenu />
			</SidebarFooter>
		</Sidebar>
	)
}
