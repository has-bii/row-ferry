import { createFormHook, createFormHookContexts } from "@tanstack/react-form"
import { AlertForm } from "./alert-form"
import { PasswordField } from "./password-field"
import { SelectField } from "./select-field"
import { SubmitButton } from "./submit-button"
import { TextField } from "./text-field"

export const { fieldContext, formContext, useFieldContext, useFormContext } =
	createFormHookContexts()

export const { useAppForm } = createFormHook({
	fieldContext,
	formContext,
	fieldComponents: {
		TextField,
		PasswordField,
		SelectField,
	},
	formComponents: {
		SubmitButton,
		AlertForm,
	},
})
