import type { ComponentProps } from "react"

type IconProps = ComponentProps<"svg">

function Icon({ children, ...props }: IconProps) {
	return (
		<svg
			viewBox="0 0 16 16"
			fill="none"
			stroke="currentColor"
			strokeLinecap="round"
			strokeLinejoin="round"
			aria-hidden="true"
			{...props}
		>
			{children}
		</svg>
	)
}

export function CheckIcon(props: IconProps) {
	return (
		<Icon strokeWidth={1.75} {...props}>
			<path d="M4 8.5 6.5 11 12 5.5" />
		</Icon>
	)
}

export function ChevronDownIcon(props: IconProps) {
	return (
		<Icon strokeWidth={1.5} {...props}>
			<path d="M4 6l4 4 4-4" />
		</Icon>
	)
}

export function XIcon(props: IconProps) {
	return (
		<Icon strokeWidth={1.5} {...props}>
			<path d="M4 4l8 8M12 4l-8 8" />
		</Icon>
	)
}
