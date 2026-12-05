import { CheckboxIndicator, Checkbox as CheckboxRoot } from "@ui-sdk/react/checkbox"
import type { ComponentProps } from "react"

import { cn } from "@/lib/cn"

import { CheckIcon } from "./icons"

export type CheckboxProps = Omit<ComponentProps<typeof CheckboxRoot>, "className" | "children"> & {
	className?: string
}

export function Checkbox({ className, ...props }: CheckboxProps) {
	return (
		<CheckboxRoot
			className={cn(
				"inline-flex size-4 shrink-0 cursor-pointer items-center justify-center rounded-sm border-[1.5px] border-border bg-background p-0 text-accent-foreground outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1 data-checked:border-accent data-checked:bg-accent data-indeterminate:border-accent data-indeterminate:bg-accent data-disabled:cursor-not-allowed data-disabled:bg-surface data-disabled:opacity-60",
				className,
			)}
			{...props}
		>
			<CheckboxIndicator className="flex">
				<CheckIcon className="size-3.5" />
			</CheckboxIndicator>
		</CheckboxRoot>
	)
}
