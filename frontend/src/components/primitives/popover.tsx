import {
	PopoverContent as PopoverContentRoot,
	Popover as PopoverRoot,
	PopoverTrigger,
} from "@ui-sdk/react/popover"
import type { ComponentProps } from "react"
import { cn } from "@/lib/cn"
import {
	popoverSideOffset,
	popoverSurfaceClassName,
	type WithStringClassName,
} from "./popover-styles"

export { PopoverRoot as Popover, PopoverTrigger }

type PopoverContentProps = WithStringClassName<ComponentProps<typeof PopoverContentRoot>>

export function PopoverContent({
	className,
	sideOffset = popoverSideOffset,
	...props
}: PopoverContentProps) {
	return (
		<PopoverContentRoot
			sideOffset={sideOffset}
			className={cn(popoverSurfaceClassName, "flex flex-col gap-1 p-3", className)}
			{...props}
		/>
	)
}
