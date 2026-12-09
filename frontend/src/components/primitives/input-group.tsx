import { Input as InputRoot } from "@ui-sdk/react/input"
import type { ComponentProps } from "react"
import { cn } from "@/lib/cn"

export function InputGroup({ className, ...props }: ComponentProps<"div">) {
	return (
		<div
			className={cn(
				"flex min-h-8 w-full items-center rounded-md border border-input bg-background transition-[border-color,box-shadow] duration-150 ease-out focus-within:ring-2 focus-within:ring-ring has-disabled:bg-muted has-aria-invalid:border-destructive",
				className,
			)}
			{...props}
		/>
	)
}

type InputGroupInputProps = Omit<ComponentProps<typeof InputRoot>, "className"> & {
	className?: string
}

export function InputGroupInput({ className, ...props }: InputGroupInputProps) {
	return (
		<InputRoot
			className={cn(
				"min-h-8 min-w-0 flex-1 bg-transparent px-2.5 font-sans text-sm text-foreground outline-none placeholder:text-muted-foreground disabled:text-muted-foreground",
				className,
			)}
			{...props}
		/>
	)
}

type InputGroupAddonProps = ComponentProps<"div"> & {
	align?: "start" | "end"
}

export function InputGroupAddon({ align = "end", className, ...props }: InputGroupAddonProps) {
	return (
		<div
			data-align={align}
			className={cn(
				"flex shrink-0 items-center text-muted-foreground",
				align === "start" ? "order-first pl-2.5" : "order-last pr-1",
				className,
			)}
			{...props}
		/>
	)
}
