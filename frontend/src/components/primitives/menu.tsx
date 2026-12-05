import {
	MenuContent as MenuContentRoot,
	MenuItemIcon,
	MenuItem as MenuItemRoot,
	Menu as MenuRoot,
	MenuSeparator as MenuSeparatorRoot,
	MenuTrigger,
} from "@ui-sdk/react/menu"
import type { ComponentProps, ReactNode } from "react"
import { cn } from "@/lib/cn"
import { popoverSurfaceClassName } from "./popover-styles"

export { MenuRoot as Menu, MenuTrigger }

type WithStringClassName<T> = Omit<T, "className" | "children"> & {
	className?: string
	children?: ReactNode
}

export function MenuContent({
	className,
	sideOffset = 8,
	...props
}: WithStringClassName<ComponentProps<typeof MenuContentRoot>>) {
	return (
		<MenuContentRoot
			sideOffset={sideOffset}
			className={cn(popoverSurfaceClassName, "flex min-w-50 flex-col p-1", className)}
			{...props}
		/>
	)
}

type MenuItemProps = WithStringClassName<
	Omit<ComponentProps<typeof MenuItemRoot>, "destructive">
> & {
	tone?: "default" | "destructive"
	icon?: ReactNode
}

export function MenuItem({ className, tone = "default", icon, children, ...props }: MenuItemProps) {
	const destructive = tone === "destructive"
	return (
		<MenuItemRoot
			destructive={destructive}
			className={cn(
				"flex min-h-8 cursor-pointer items-center gap-2 rounded-sm px-2 text-foreground no-underline outline-none data-highlighted:bg-accent data-highlighted:text-accent-foreground data-disabled:cursor-not-allowed data-disabled:bg-transparent data-disabled:text-subtle-foreground",
				destructive &&
					"text-destructive data-highlighted:bg-destructive/10 data-highlighted:text-destructive",
				className,
			)}
			{...props}
		>
			{icon && (
				<MenuItemIcon
					className={cn(
						"flex shrink-0 text-muted-foreground in-data-highlighted:text-accent-foreground in-data-disabled:text-subtle-foreground",
						destructive && "text-destructive in-data-highlighted:text-destructive",
					)}
				>
					{icon}
				</MenuItemIcon>
			)}
			{children}
		</MenuItemRoot>
	)
}

export function MenuSeparator({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof MenuSeparatorRoot>>) {
	return <MenuSeparatorRoot className={cn("my-1 h-px bg-border", className)} {...props} />
}
