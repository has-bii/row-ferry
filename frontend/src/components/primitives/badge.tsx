import { cva, type VariantProps } from "class-variance-authority"
import type { ComponentProps } from "react"

import { cn } from "@/lib/cn"

const dotVariants = cva("size-1.5 shrink-0 rounded-full", {
	variants: {
		tone: {
			success: "bg-success",
			danger: "bg-destructive",
			warning: "bg-warning",
			info: "bg-info",
			muted: "bg-muted-foreground",
		},
	},
	defaultVariants: { tone: "muted" },
})

export type BadgeProps = ComponentProps<"span"> & VariantProps<typeof dotVariants>

export function Badge({ tone, className, children, ...props }: BadgeProps) {
	return (
		<span
			className={cn(
				"inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-2 py-0.5 font-sans text-xs font-medium text-foreground",
				className,
			)}
			{...props}
		>
			<span aria-hidden="true" className={dotVariants({ tone })} />
			{children}
		</span>
	)
}
