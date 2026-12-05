import { IconCheck, IconChevronDown } from "@tabler/icons-react"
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
				"flex min-h-8 w-full max-w-60 cursor-pointer items-center justify-between gap-2 rounded-md border border-input bg-background px-2.5 font-sans text-sm text-foreground outline-none transition-[border-color,box-shadow] duration-150 ease-out focus-visible:ring-2 focus-visible:ring-ring data-placeholder:text-muted-foreground data-disabled:cursor-not-allowed data-disabled:bg-muted data-disabled:text-muted-foreground aria-invalid:border-destructive",
				className,
			)}
			{...props}
		>
			{children ?? <SelectValue />}
			<IconChevronDown
				size={16}
				stroke={2.25}
				aria-hidden
				className="shrink-0 text-muted-foreground transition-transform duration-200 ease-out in-data-open:rotate-180 motion-reduce:transition-none"
			/>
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
				"z-50 max-h-(--available-height) min-w-(--anchor-width) overflow-y-auto rounded-md border border-border bg-popover p-1 font-sans text-sm text-foreground shadow-md outline-none origin-(--transform-origin) transition-[opacity,scale] duration-150 ease-out data-starting-style:scale-96 data-starting-style:opacity-0 data-ending-style:scale-96 data-ending-style:opacity-0 data-ending-style:duration-100 motion-reduce:data-starting-style:scale-100 motion-reduce:data-ending-style:scale-100",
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
				"flex min-h-8 cursor-pointer items-center justify-between gap-2 rounded-sm px-2 outline-none data-disabled:cursor-not-allowed data-disabled:text-muted-foreground data-highlighted:bg-accent data-highlighted:text-accent-foreground",
				className,
			)}
			{...props}
		>
			{children}
			<SelectItemIndicator className="flex text-primary">
				<IconCheck size={16} stroke={2.25} aria-hidden />
			</SelectItemIndicator>
		</SelectItemRoot>
	)
}
