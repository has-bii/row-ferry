import type { ComponentProps } from "react"

import { cn } from "@/lib/cn"

type SkeletonProps = ComponentProps<"span"> & { shape?: "line" | "block" }

export function Skeleton({ shape = "line", className, ...props }: SkeletonProps) {
	return (
		<span
			aria-hidden
			className={cn(
				"block max-w-full bg-accent",
				shape === "line" ? "rounded-full" : "rounded-sm",
				className,
			)}
			{...props}
		/>
	)
}
