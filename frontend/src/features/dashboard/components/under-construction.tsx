import { Badge } from "@/components/primitives/badge"

export function UnderConstruction({ title, description }: { title: string; description: string }) {
	return (
		<div className="mx-auto flex max-w-5xl flex-col gap-2 px-4 py-6 sm:px-6 sm:py-10">
			<div className="flex flex-wrap items-center gap-3">
				<h1 className="m-0 text-2xl font-semibold text-foreground-strong">{title}</h1>
				<Badge>In development</Badge>
			</div>
			<p className="m-0 text-base text-muted-foreground">{description}</p>
		</div>
	)
}
