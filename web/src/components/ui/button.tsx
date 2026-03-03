import { Button as ButtonPrimitive } from "@base-ui/react/button"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

// The main action wears the school's colour, solid. Dangerous actions are only ever an
// outline with red words, so the two can't be confused in a maroon school.
const buttonVariants = cva(
  "inline-flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-md border px-3.5 text-sm font-medium whitespace-nowrap no-underline transition-[background-color,border-color,color,transform] duration-150 select-none active:translate-y-px disabled:cursor-not-allowed disabled:opacity-55 disabled:active:translate-y-0 pointer-coarse:min-h-11 [&_svg]:size-4 [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        default: "border-transparent bg-school text-paper hover:bg-school-strong",
        outline: "border-rule-strong/60 bg-paper text-ink hover:border-rule-strong hover:bg-wash",
        ghost: "border-transparent text-ink hover:bg-wash",
        destructive: "border-bad/50 bg-paper text-bad hover:border-bad hover:bg-bad-wash",
      },
      size: { default: "h-9", sm: "h-8 px-2.5 text-xs", lg: "h-11 px-5 text-base" },
    },
    defaultVariants: { variant: "default", size: "default" },
  }
)

function Button({
  className,
  variant,
  size,
  pending = false,
  disabled,
  children,
  ...props
}: ButtonPrimitive.Props & VariantProps<typeof buttonVariants> & { pending?: boolean }) {
  return (
    <ButtonPrimitive
      data-slot="button"
      disabled={disabled || pending}
      aria-busy={pending || undefined}
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    >
      {pending && <span aria-hidden className="size-3.5 animate-spin rounded-full border-2 border-current border-r-transparent" />}
      {children}
    </ButtonPrimitive>
  )
}

export { Button, buttonVariants }
