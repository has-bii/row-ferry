import { Input as InputRoot } from "@ui-sdk/react/input"
import type { ComponentProps } from "react"

import { cn } from "@/lib/cn"

export const inputClassName =
	"min-h-8 w-full max-w-60 rounded-md border border-input bg-background px-2.5 font-sans text-sm text-foreground outline-none transition-[border-color,box-shadow] duration-150 ease-out placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring disabled:bg-muted disabled:text-muted-foreground aria-invalid:border-destructive data-invalid:border-destructive"

export type InputProps = Omit<ComponentProps<typeof InputRoot>, "className"> & {
	className?: string
}

export function Input({ className, ...props }: InputProps) {
	return <InputRoot className={cn(inputClassName, className)} {...props} />
}
