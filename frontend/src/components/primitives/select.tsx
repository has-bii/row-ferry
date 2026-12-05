import {
	SelectContent as SelectContentRoot,
	SelectItemIndicator,
	SelectItem as SelectItemRoot,
	Select as SelectRoot,
	SelectTrigger as SelectTriggerRoot,
	SelectValue,
} from "@ui-sdk/react/select"
import type { ComponentProps, ReactNode } from "react"

import { cn } from "@/lib/cn"

import { CheckIcon, ChevronDownIcon } from "./icons"

export { SelectRoot as Select, SelectValue }

type WithStringClassName<T> = Omit<T, "className" | "children"> & {
	className?: string
	children?: ReactNode
}

export function SelectTrigger({
	className,
	children,
	...props
}: WithStringClassName<ComponentProps<typeof SelectTriggerRoot>>) {
	return (
		<SelectTriggerRoot
			className={cn(
				"flex min-h-8 w-full max-w-60 cursor-pointer items-center justify-between gap-2 rounded-md border border-border bg-background px-2.5 font-sans text-sm text-foreground outline-none focus-visible:ring-2 focus-visible:ring-ring data-placeholder:text-muted data-disabled:cursor-not-allowed data-disabled:bg-surface data-disabled:text-muted aria-invalid:border-danger",
				className,
			)}
			{...props}
		>
			{children ?? <SelectValue />}
			<ChevronDownIcon className="size-4 shrink-0 text-muted" />
		</SelectTriggerRoot>
	)
}

export function SelectContent({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof SelectContentRoot>>) {
	return (
		<SelectContentRoot
			sideOffset={4}
			className={cn(
				"z-50 max-h-(--available-height) min-w-(--anchor-width) overflow-y-auto rounded-md border border-border bg-background p-1 font-sans text-sm text-foreground shadow-md outline-none",
				className,
			)}
			{...props}
		/>
	)
}

export function SelectItem({
	className,
	children,
	...props
}: WithStringClassName<ComponentProps<typeof SelectItemRoot>>) {
	return (
		<SelectItemRoot
			className={cn(
				"flex min-h-8 cursor-pointer items-center justify-between gap-2 rounded-sm px-2 outline-none data-disabled:cursor-not-allowed data-disabled:text-muted data-highlighted:bg-surface",
				className,
			)}
			{...props}
		>
			{children}
			<SelectItemIndicator className="flex text-accent">
				<CheckIcon className="size-4" />
			</SelectItemIndicator>
		</SelectItemRoot>
	)
}
