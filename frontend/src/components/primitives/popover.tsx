import {
	PopoverClose,
	PopoverContent as PopoverContentRoot,
	PopoverDescription,
	Popover as PopoverRoot,
	PopoverTitle,
	PopoverTrigger,
} from "@ui-sdk/react/popover"
import type { ComponentProps, ReactNode } from "react"
import { cn } from "@/lib/cn"
import { popoverSurfaceClassName } from "./popover-styles"

export { PopoverClose, PopoverDescription, PopoverRoot as Popover, PopoverTitle, PopoverTrigger }

type PopoverContentProps = Omit<
	ComponentProps<typeof PopoverContentRoot>,
	"className" | "children"
> & {
	className?: string
	children?: ReactNode
}

export function PopoverContent({ className, sideOffset = 8, ...props }: PopoverContentProps) {
	return (
		<PopoverContentRoot
			sideOffset={sideOffset}
			className={cn(popoverSurfaceClassName, "flex flex-col gap-1 p-3", className)}
			{...props}
		/>
	)
}
