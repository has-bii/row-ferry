import { cva } from "class-variance-authority"
import type { ComponentProps, ComponentType, ReactNode } from "react"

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

const sidebarMenuButtonVariants = cva(
	"flex w-full cursor-pointer items-center gap-2 rounded-md border-0 bg-transparent text-left text-sm no-underline transition-[background-color,color,scale] duration-150 ease-out focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring active:bg-accent data-open:bg-accent",
	{
		variants: {
			size: {
				default: "h-8 px-2",
				lg: "min-h-12 p-2 active:scale-[0.98] motion-reduce:active:scale-100",
			},
			isActive: {
				true: "bg-accent font-medium text-foreground-strong",
				false: "[@media(hover:hover)]:hover:bg-accent [@media(hover:hover)]:hover:text-foreground",
			},
		},
		compoundVariants: [
			{ size: "default", isActive: false, className: "text-muted-foreground" },
			{ size: "lg", isActive: false, className: "text-foreground" },
		],
		defaultVariants: { size: "default", isActive: false },
	},
)

type SidebarMenuButtonBaseProps = {
	size?: "default" | "lg"
	icon?: IconComponent
	activeIcon?: IconComponent
	isActive?: boolean
	className?: string
	children?: ReactNode
}

export type SidebarMenuButtonProps = SidebarMenuButtonBaseProps &
	(
		| (Omit<ComponentProps<"a">, keyof SidebarMenuButtonBaseProps> & { href: string })
		| (Omit<ComponentProps<"button">, keyof SidebarMenuButtonBaseProps> & { href?: undefined })
	)

export function SidebarMenuButton({
	size = "default",
	icon: Icon,
	activeIcon: ActiveIcon,
	isActive = false,
	className,
	children,
	...props
}: SidebarMenuButtonProps) {
	const ShownIcon = isActive ? (ActiveIcon ?? Icon) : Icon
	const content = (
		<>
			{ShownIcon && <ShownIcon size={16} stroke={2.25} aria-hidden />}
			{children}
		</>
	)
	const classes = cn(sidebarMenuButtonVariants({ size, isActive }), className)
	if (props.href !== undefined) {
		return (
			<a
				aria-current={isActive ? "page" : undefined}
				className={classes}
				{...(props as ComponentProps<"a">)}
			>
				{content}
			</a>
		)
	}
	return (
		<button type="button" className={classes} {...(props as ComponentProps<"button">)}>
			{content}
		</button>
	)
}

export function SidebarFooter({ className, ...props }: ComponentProps<"div">) {
	return <div className={cn("shrink-0 p-2", className)} {...props} />
}

export function SidebarInset({ className, ...props }: ComponentProps<"main">) {
	return <main className={cn("min-h-svh pl-60", className)} {...props} />
}
