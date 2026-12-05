import { cn } from "@/lib/cn"

const ferryPath =
	"M11 2h2v2h-2zM2 3h6v1H2zM10 4h4v1h-4zM10 5h1v1h-1zM13 5h1v1h-1zM2 5h6v1H2zM10 6h4v3h-4zM2 7h6v1H2zM1 9h14v1H1zM2 10h12v1H2zM3 11h10v1H3zM1 13h3v1H1zM6 13h3v1H6zM11 13h3v1h-3z"

type LogoProps = {
	variant?: "mark" | "lockup"
	className?: string
}

export function Logo({ variant = "lockup", className }: LogoProps) {
	const mark = (
		<svg
			viewBox="0 0 16 16"
			width={32}
			height={32}
			shapeRendering="crispEdges"
			fill="currentColor"
			aria-hidden
			className="text-foreground-strong"
		>
			<path d={ferryPath} />
		</svg>
	)

	if (variant === "mark") return <span className={className}>{mark}</span>

	return (
		<span className={cn("inline-flex items-center gap-2.5", className)}>
			{mark}
			<span className="text-xl font-semibold text-foreground-strong">RowFerry</span>
		</span>
	)
}
