package main

const adultWaitTicks = 20 * tps

func (wm *worm) updateIdleForm() {
	if wm.model().adultDraw == nil {
		return
	}
	if wm.idleControlTicks >= adultWaitTicks && wm.ground && !wm.chute && !wm.rope {
		wm.adultProgress = min(1, wm.adultProgress+1.0/(tps*.72))
		if wm.adultProgress == 1 {
			wm.adultTicks = (wm.adultTicks + 1) % (4 * tps)
		}
		return
	}
	wm.adultProgress = max(0, wm.adultProgress-1.0/(tps*.46))
	if wm.adultProgress == 0 {
		wm.adultTicks = 0
	}
}

func (wm *worm) adultBlend() float32 {
	p := wm.adultProgress
	return p * p * (3 - 2*p)
}

func (wm *worm) visualHeight() float32 {
	return wm.height() + wm.adultBlend()*(wm.model().adultHeight-wm.height())
}
