import { Button } from "@/components/primitives/button"
import { useFormContext } from "."

type SubmitButtonProps = {
	label?: string
}

export function SubmitButton({ label }: SubmitButtonProps) {
	const form = useFormContext()

	return (
		<form.Subscribe
			selector={(state) => state.isSubmitting}
			children={(isSubmitting) => (
				<Button type="submit" loading={isSubmitting}>
					{label}
				</Button>
			)}
		/>
	)
}
