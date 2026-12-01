const field = {
  slots: { base: 'rounded-xl' },
  variants: {
    size: {
      md: { base: 'py-2 text-base/5 sm:text-sm/5' },
      lg: { base: 'py-2.5 text-base/5 sm:text-sm/5' }
    }
  }
}

export default defineAppConfig({
  ui: {
    colors: { primary: 'forest', secondary: 'ems', success: 'forest', info: 'ems', warning: 'amber', error: 'red', neutral: 'zinc' },
    button: {
      slots: { base: 'rounded-full' },
      variants: {
        size: {
          sm: { base: 'px-3 py-1.5 text-xs gap-1.5' },
          md: { base: 'px-4 py-2 text-sm gap-2' },
          lg: { base: 'px-5 py-2.5 text-sm gap-2' }
        }
      },
      compoundVariants: [
        {
          color: 'primary',
          variant: 'solid',
          class: 'text-white bg-forest-600 hover:bg-forest-700 active:bg-forest-700 disabled:bg-forest-600 aria-disabled:bg-forest-600 outline-forest-600/40'
        },
        { square: true, size: 'md', class: 'p-2' },
        { square: true, size: 'lg', class: 'p-2.5' }
      ]
    },
    badge: {
      variants: {
        size: {
          xs: { base: 'rounded-full' },
          sm: { base: 'rounded-full px-2' },
          md: { base: 'rounded-full px-2.5' },
          lg: { base: 'rounded-full px-3' },
          xl: { base: 'rounded-full px-3.5' }
        }
      }
    },
    card: {
      slots: {
        root: 'rounded-3xl',
        header: 'px-5 pt-5 pb-0 sm:px-6 sm:pt-6 text-base font-semibold text-highlighted',
        body: 'p-5 sm:p-6',
        footer: 'px-5 pb-5 pt-0 sm:px-6 sm:pb-6'
      },
      variants: { variant: { outline: { root: 'ring-0 divide-y-0' } } }
    },
    input: field,
    select: { ...field, slots: { base: 'rounded-xl', content: 'rounded-2xl' } },
    selectMenu: { ...field, slots: { base: 'rounded-xl', content: 'rounded-2xl' } },
    textarea: { slots: { base: 'rounded-xl' } },
    inputDate: field,
    inputTime: field,
    calendar: {
      compoundVariants: [{
        color: 'primary',
        variant: 'solid',
        class: { cellTrigger: 'data-selected:bg-pill data-selected:text-on-pill data-today:not-data-selected:font-semibold' }
      }]
    },
    table: {
      slots: {
        th: 'py-3 font-medium text-muted bg-muted',
        td: 'py-3.5 text-default tabular-nums',
        tbody: '[&>tr]:transition-colors [&>tr]:hover:bg-muted/50',
        separator: 'hidden'
      }
    },
    tabs: {
      compoundVariants: [
        { orientation: 'horizontal', variant: 'pill', class: { root: 'items-start', list: 'w-fit max-w-full overflow-x-auto rounded-full', trigger: 'grow-0' } },
        {
          color: 'primary',
          variant: 'pill',
          class: { list: 'bg-default', indicator: 'bg-pill rounded-full shadow-none', trigger: 'rounded-full px-4 data-[state=active]:text-on-pill' }
        }
      ]
    },
    modal: {
      slots: {
        content: 'divide-y-0',
        header: 'min-h-0 px-5 pt-5 pb-0 sm:px-6 sm:pt-6',
        title: 'text-lg font-semibold',
        body: 'px-5 py-5 sm:px-6',
        footer: 'justify-end px-5 pb-5 pt-0 sm:px-6 sm:pb-6'
      },
      variants: { fullscreen: { false: { content: 'rounded-3xl ring-0' } } }
    },
    slideover: {
      slots: { content: 'divide-y-0', header: 'min-h-0 px-5 pt-5 pb-0', title: 'text-lg font-semibold', body: 'px-5 py-5' }
    },
    dropdownMenu: { slots: { content: 'rounded-2xl', item: 'before:rounded-lg' } },
    popover: { slots: { content: 'rounded-2xl' } },
    tooltip: { slots: { content: 'rounded-lg' } },
    alert: { slots: { root: 'rounded-2xl' } },
    toast: { slots: { root: 'rounded-2xl' } },
    skeleton: { base: 'rounded-2xl bg-accented/70' }
  }
})
