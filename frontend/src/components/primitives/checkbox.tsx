import { IconCheck } from "@tabler/icons-react"
import { CheckboxIndicator, Checkbox as CheckboxRoot } from "@ui-sdk/react/checkbox"
import type { ComponentProps } from "react"
import { Icon } from "@/components/primitives/icon"
import { cn } from "@/lib/cn"

export type CheckboxProps = Omit<ComponentProps<typeof CheckboxRoot>, "className" | "children"> & {
	className?: string
}

export function Checkbox({ className, ...props }: CheckboxProps) {
	return (
		<CheckboxRoot
			className={cn(
				"inline-flex size-4 shrink-0 cursor-pointer items-center justify-center rounded-sm border-[1.5px] border-border bg-background p-0 text-primary-foreground outline-none transition-[background-color,border-color,scale] duration-150 ease-out active:scale-[0.92] motion-reduce:active:scale-100 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1 data-checked:border-primary data-checked:bg-primary data-indeterminate:border-primary data-indeterminate:bg-primary data-disabled:cursor-not-allowed data-disabled:bg-muted data-disabled:opacity-60",
				className,
			)}
			{...props}
		>
			<CheckboxIndicator className="flex transition-[opacity,scale] duration-150 ease-out data-starting-style:scale-50 data-starting-style:opacity-0 data-ending-style:scale-50 data-ending-style:opacity-0 data-ending-style:duration-100 motion-reduce:data-starting-style:scale-100 motion-reduce:data-ending-style:scale-100">
				<Icon icon={IconCheck} />
			</CheckboxIndicator>
		</CheckboxRoot>
	)
}
