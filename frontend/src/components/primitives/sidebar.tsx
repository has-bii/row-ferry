import { cva } from "class-variance-authority"
import type { ComponentProps, ComponentType } from "react"

import { cn } from "@/lib/cn"

export function Sidebar({ className, ...props }: ComponentProps<"aside">) {
	return (
		<aside
			className={cn(
				"fixed inset-y-0 left-0 flex w-60 flex-col border-r border-border bg-card",
				className,
			)}
			{...props}
		/>
	)
}

export function SidebarHeader({ className, ...props }: ComponentProps<"div">) {
	return <div className={cn("shrink-0 p-4", className)} {...props} />
}

export function SidebarContent({ className, ...props }: ComponentProps<"div">) {
	return <div className={cn("min-h-0 flex-1 overflow-y-auto", className)} {...props} />
}

export function SidebarGroup({ className, ...props }: ComponentProps<"div">) {
	return <div className={cn("p-2", className)} {...props} />
}

export function SidebarMenu({ className, ...props }: ComponentProps<"ul">) {
	return <ul className={cn("m-0 flex list-none flex-col gap-0.5 p-0", className)} {...props} />
}

export function SidebarMenuItem(props: ComponentProps<"li">) {
	return <li {...props} />
}

type IconComponent = ComponentType<{ size?: number; stroke?: number; "aria-hidden"?: boolean }>

export const sidebarMenuButtonVariants = cva(
	"flex w-full items-center gap-2 rounded-md text-left text-sm no-underline transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring",
	{
		variants: {
			size: {
				default: "h-8 px-2",
				lg: "h-12 cursor-pointer border-0 bg-transparent p-2 data-open:bg-accent",
			},
			isActive: {
				true: "bg-accent font-medium text-foreground-strong",
				false: "text-muted-foreground",
			},
		},
		defaultVariants: { size: "default", isActive: false },
	},
)

export type SidebarMenuButtonProps = ComponentProps<"a"> & {
	icon: IconComponent
	activeIcon: IconComponent
	isActive?: boolean
}

export function SidebarMenuButton({
	icon: Icon,
	activeIcon: ActiveIcon,
	isActive = false,
	className,
	children,
	...props
}: SidebarMenuButtonProps) {
	const ShownIcon = isActive ? ActiveIcon : Icon
	return (
		<a
			aria-current={isActive ? "page" : undefined}
			className={cn(sidebarMenuButtonVariants({ isActive }), className)}
			{...props}
		>
			<ShownIcon size={16} stroke={2.25} aria-hidden />
			{children}
		</a>
	)
}

export function SidebarFooter({ className, ...props }: ComponentProps<"div">) {
	return <div className={cn("shrink-0 p-2", className)} {...props} />
}

export function SidebarInset({ className, ...props }: ComponentProps<"main">) {
	return <main className={cn("min-h-svh pl-60", className)} {...props} />
}
