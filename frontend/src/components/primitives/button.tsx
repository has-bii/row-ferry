import { IconLoader2 } from "@tabler/icons-react"
import { cva, type VariantProps } from "class-variance-authority"
import type { ComponentProps } from "react"
import { Icon } from "@/components/primitives/icon"

import { cn } from "@/lib/cn"

export const buttonVariants = cva(
	"relative inline-flex shrink-0 cursor-pointer items-center justify-center rounded-md whitespace-nowrap font-sans text-sm font-medium transition-[color,background-color,border-color,scale] duration-150 ease-out outline-none select-none active:scale-[0.97] motion-reduce:active:scale-100 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1 disabled:pointer-events-none disabled:not-aria-busy:opacity-40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
	{
		variants: {
			variant: {
				primary: "bg-primary text-primary-foreground hover:bg-primary-hover",
				secondary: "bg-secondary text-secondary-foreground hover:bg-secondary-hover",
				ghost: "text-foreground hover:bg-accent hover:text-accent-foreground",
				destructive: "bg-destructive text-destructive-foreground hover:bg-destructive-hover",
			},
			size: {
				default:
					"h-8 gap-1.5 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
				xs: "h-6 gap-1 rounded-[min(var(--radius-md),10px)] px-2 text-xs has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3",
				sm: "h-7 gap-1 rounded-[min(var(--radius-md),12px)] px-2.5 text-[0.8rem] has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3.5",
				lg: "h-9 gap-1.5 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
				icon: "size-8",
				"icon-xs":
					"size-6 rounded-[min(var(--radius-md),10px)] [&_svg:not([class*='size-'])]:size-3",
				"icon-sm": "size-7 rounded-[min(var(--radius-md),12px)]",
				"icon-lg": "size-9",
			},
		},
		defaultVariants: { variant: "primary", size: "default" },
	},
)

export type ButtonProps = ComponentProps<"button"> &
	VariantProps<typeof buttonVariants> & { loading?: boolean }

export function Button({
	variant,
	size,
	className,
	type = "button",
	loading = false,
	disabled,
	children,
	...props
}: ButtonProps) {
	return (
		<button
			type={type}
			className={cn(buttonVariants({ variant, size }), className)}
			disabled={disabled || loading}
			aria-busy={loading || undefined}
			{...props}
		>
			<span className={cn("inline-flex items-center gap-[inherit]", loading && "opacity-0")}>
				{children}
			</span>
			{loading && (
				<Icon
					icon={IconLoader2}
					className="absolute top-1/2 left-1/2 -translate-1/2 animate-spin"
				/>
			)}
		</button>
	)
}
