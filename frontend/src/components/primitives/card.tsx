import type { ComponentProps } from "react"

import { cn } from "@/lib/cn"

export function Card({ className, ...props }: ComponentProps<"div">) {
	return (
		<div
			className={cn(
				"flex flex-col items-start gap-2 rounded-lg border border-border bg-card p-4",
				className,
			)}
			{...props}
		/>
	)
}

export function CardTitle({ className, ...props }: ComponentProps<"h3">) {
	return (
		<h3
			className={cn("m-0 text-base font-semibold text-foreground-strong", className)}
			{...props}
		/>
	)
}

export function CardDescription({ className, ...props }: ComponentProps<"p">) {
	return <p className={cn("m-0 text-sm text-muted-foreground", className)} {...props} />
}
