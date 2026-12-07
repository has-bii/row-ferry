import { IconLoader2 } from "@tabler/icons-react"
import { cva, type VariantProps } from "class-variance-authority"
import type { ComponentProps } from "react"
import { Icon } from "@/components/primitives/icon"

import { cn } from "@/lib/cn"

export const buttonVariants = cva(
	"relative inline-flex min-h-8 cursor-pointer items-center justify-center gap-2 rounded-md px-3 font-sans text-sm font-medium transition-[color,background-color,border-color,scale] duration-150 ease-out outline-none select-none active:scale-[0.97] motion-reduce:active:scale-100 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1 disabled:pointer-events-none disabled:not-aria-busy:opacity-40",
	{
		variants: {
			variant: {
				primary: "bg-primary text-primary-foreground hover:bg-primary-hover",
				secondary: "bg-secondary text-secondary-foreground hover:bg-secondary-hover",
				ghost: "text-foreground hover:bg-accent hover:text-accent-foreground",
				destructive: "bg-destructive text-destructive-foreground hover:bg-destructive-hover",
			},
		},
		defaultVariants: { variant: "primary" },
	},
)

export type ButtonProps = ComponentProps<"button"> &
	VariantProps<typeof buttonVariants> & { loading?: boolean }

export function Button({
	variant,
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
			className={cn(buttonVariants({ variant }), className)}
			disabled={disabled || loading}
			aria-busy={loading || undefined}
			{...props}
		>
			<span className={cn("inline-flex items-center gap-2", loading && "opacity-0")}>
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
