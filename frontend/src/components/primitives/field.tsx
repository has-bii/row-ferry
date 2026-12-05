import {
	FieldDescription as FieldDescriptionRoot,
	FieldError as FieldErrorRoot,
	FieldLabel as FieldLabelRoot,
	Field as FieldRoot,
} from "@ui-sdk/react/field"
import type { ComponentProps, ReactNode } from "react"

import { cn } from "@/lib/cn"

type WithStringClassName<T> = Omit<T, "className" | "children"> & {
	className?: string
	children?: ReactNode
}

export function Field({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof FieldRoot>>) {
	return <FieldRoot className={cn("flex w-full max-w-60 flex-col gap-1.5", className)} {...props} />
}

export function FieldLabel({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof FieldLabelRoot>>) {
	return (
		<FieldLabelRoot
			className={cn(
				"flex items-center gap-2 font-sans text-sm font-medium text-foreground data-disabled:text-muted-foreground",
				className,
			)}
			{...props}
		/>
	)
}

export function FieldDescription({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof FieldDescriptionRoot>>) {
	return (
		<FieldDescriptionRoot
			className={cn("m-0 font-sans text-xs text-muted-foreground", className)}
			{...props}
		/>
	)
}

export function FieldError({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof FieldErrorRoot>>) {
	return (
		<FieldErrorRoot className={cn("font-sans text-xs text-destructive", className)} {...props} />
	)
}
