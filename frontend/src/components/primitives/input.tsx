import type { ComponentProps } from "react"

import { cn } from "@/lib/cn"

export const inputClassName =
	"min-h-8 w-full max-w-60 rounded-md border border-border bg-background px-2.5 font-sans text-sm text-foreground outline-none placeholder:text-muted focus-visible:ring-2 focus-visible:ring-ring disabled:bg-surface disabled:text-muted aria-invalid:border-danger"

export function Input({ className, ...props }: ComponentProps<"input">) {
	return <input className={cn(inputClassName, className)} {...props} />
}
