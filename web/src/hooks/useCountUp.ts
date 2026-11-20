import { ref, type Ref } from 'vue'

interface CountUpOptions {
  duration?: number
  threshold?: number
}

export function useCountUp(
  targets: Ref<{ value: number; display: number }[]>,
  options: CountUpOptions = {}
) {
  const duration = options.duration ?? 2000
  const threshold = options.threshold ?? 0.3
  const itemRefs = ref<HTMLElement[]>([])
  let observer: IntersectionObserver | null = null
  let rafIds: number[] = []

  function easeOutQuart(t: number): number {
    return 1 - Math.pow(1 - t, 4)
  }

  function animateCount(index: number) {
    const stat = targets.value[index]
    if (!stat || stat.display > 0) return
    const startTime = performance.now()

    function step(now: number) {
      const elapsed = now - startTime
      const progress = Math.min(elapsed / duration, 1)
      targets.value[index].display = Math.floor(easeOutQuart(progress) * stat.value)
      if (progress < 1) {
        rafIds.push(requestAnimationFrame(step))
      } else {
        targets.value[index].display = stat.value
      }
    }
    rafIds.push(requestAnimationFrame(step))
  }

  function startObserving() {
    if (!('IntersectionObserver' in window)) {
      targets.value.forEach((_, i) => {
        targets.value[i].display = targets.value[i].value
      })
      return
    }

    observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            const idx = itemRefs.value.indexOf(entry.target as HTMLElement)
            if (idx >= 0) {
              animateCount(idx)
              observer?.unobserve(entry.target)
            }
          }
        })
      },
      { threshold }
    )

    itemRefs.value.forEach((el) => {
      if (el) observer?.observe(el)
    })
  }

  function stopObserving() {
    observer?.disconnect()
    rafIds.forEach((id) => cancelAnimationFrame(id))
    rafIds = []
  }

  return { itemRefs, startObserving, stopObserving }
}
