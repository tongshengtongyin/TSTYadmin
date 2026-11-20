import { ref, onMounted, onUnmounted, type Directive, type DirectiveBinding } from 'vue'

interface ScrollAnimationOptions {
  threshold?: number
  rootMargin?: string
  once?: boolean
  slideDirection?: 'up' | 'left' | 'right' | 'none'
}

const observers = new Map<string, IntersectionObserver>()
let globalCounter = 0

function getObserverKey(options: ScrollAnimationOptions): string {
  return `${options.threshold ?? 0.1}-${options.rootMargin ?? '0px 0px -50px 0px'}-${options.once ?? true}`
}

function getOrCreateObserver(options: ScrollAnimationOptions): IntersectionObserver {
  const key = getObserverKey(options)
  let observer = observers.get(key)
  if (!observer) {
    observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          const el = entry.target as HTMLElement
          const bindingData = (el as any).__scrollAnimData__
          if (entry.isIntersecting) {
            el.classList.add('animate-in')
            if (bindingData?.once !== false) {
              observer?.unobserve(el)
            }
          } else if (bindingData?.once === false) {
            el.classList.remove('animate-in')
          }
        })
      },
      {
        root: null,
        rootMargin: options.rootMargin ?? '0px 0px -50px 0px',
        threshold: options.threshold ?? 0.1,
      }
    )
    observers.set(key, observer)
  }
  return observer
}

export const vScrollAnim: Directive = {
  mounted(el: HTMLElement, binding: DirectiveBinding) {
    const options: ScrollAnimationOptions = binding.value || {}
    const slideDirection = options.slideDirection ?? 'up'
    const once = options.once ?? true

    el.classList.add('animate-on-scroll')
    if (slideDirection === 'left') el.classList.add('slide-left')
    else if (slideDirection === 'right') el.classList.add('slide-right')

    ;(el as any).__scrollAnimData__ = { once }

    const observer = getOrCreateObserver({ ...options, once })
    observer.observe(el)
  },
  unmounted(el: HTMLElement) {
    const bindingData = (el as any).__scrollAnimData__
    if (bindingData) {
      const key = getObserverKey(bindingData)
      const observer = observers.get(key)
      observer?.unobserve(el)
    }
  },
}

export function useScrollAnimation() {
  return { vScrollAnim }
}
