import { useSelector } from "@tanstack/react-form"
import type { ComponentProps } from "react"
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/primitives/field"
import { Input } from "@/components/primitives/input"
import { useFieldContext } from "."
import { errorText } from "./error-text"
import { useIsSubmitting } from "./use-is-submitting"

type TextFieldProps = ComponentProps<typeof Input> & {
	label?: string
	description?: string
}

export function TextField({ label, description, ...props }: TextFieldProps) {
	const field = useFieldContext<string>()

	const errors = useSelector(field.store, (state) => state.meta.errors)

	const isSubmitting = useIsSubmitting()

	const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid

	return (
		<Field name={field.name} invalid={isInvalid} disabled={isSubmitting}>
			{label && <FieldLabel htmlFor={field.name}>{label}</FieldLabel>}
			<Input
				{...props}
				id={field.name}
				name={field.name}
				value={field.state.value}
				onBlur={field.handleBlur}
				onChange={(e) => field.handleChange(e.target.value)}
			/>
			{isInvalid ? (
				<FieldError match>{errorText(errors)}</FieldError>
			) : (
				description && <FieldDescription>{description}</FieldDescription>
			)}
		</Field>
	)
}
