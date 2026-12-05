import type { ReactNode } from "react"

export const popoverSurfaceClassName =
	"z-50 rounded-md border border-border bg-popover font-sans text-sm text-popover-foreground shadow-md outline-none origin-(--transform-origin) transition-[opacity,scale] duration-150 ease-out data-starting-style:scale-96 data-starting-style:opacity-0 data-ending-style:scale-96 data-ending-style:opacity-0 motion-reduce:data-starting-style:scale-100 motion-reduce:data-ending-style:scale-100"

export const popoverSideOffset = 8

export type WithStringClassName<T> = Omit<T, "className" | "children"> & {
	className?: string
	children?: ReactNode
}
