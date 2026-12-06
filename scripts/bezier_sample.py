"""Render the built-in cubic Bézier lesson with Manim Community."""
import numpy as np
from manim import (
    Create, DashedLine, Dot, FadeIn, FadeOut, Line, ParametricFunction,
    Scene, Text, UP, DOWN, ValueTracker, VGroup, always_redraw, linear,
)

PAPER = "#f6f2eb"
INK = "#29241f"
RED = "#a74448"
TEAL = "#276a61"
MUTED = "#79736e"


def lerp(a, b, t):
    return a * (1 - t) + b * t


def casteljau(points, t):
    level1 = [lerp(a, b, t) for a, b in zip(points, points[1:])]
    level2 = [lerp(a, b, t) for a, b in zip(level1, level1[1:])]
    return level1, level2, lerp(*level2, t)


class BezierSample(Scene):
    def construct(self):
        self.camera.background_color = PAPER
        title = Text("三次贝塞尔曲线", color=INK, font_size=42).to_edge(UP, buff=.33)
        def caption(s):
            return Text(s, color=INK, font_size=27).to_edge(DOWN, buff=.33)

        controls = [np.array([x, y, 0.]) for x, y in [(-4, -1.5), (-2.3, 2.05), (2.15, -1.65), (4, 1.05)]]
        handle = ValueTracker(controls[1][1])
        def points():
            return [controls[0], np.array([controls[1][0], handle.get_value(), 0.]), *controls[2:]]
        def polygon():
            pp = points()
            lines = [DashedLine(a, b, color=MUTED, stroke_width=2, dash_length=.14) for a,b in zip(pp, pp[1:])]
            dots = [Dot(q, radius=.095, color=INK) for q in pp]
            labels = [Text(f"P{i}", color=INK, font_size=23).next_to(d, UP if i in (1,3) else DOWN, buff=.11) for i,d in enumerate(dots)]
            return VGroup(*lines, *dots, *labels)
        def curve():
            pp = points()
            return ParametricFunction(lambda t: casteljau(pp, t)[2], t_range=[0,1,.035], color=RED, stroke_width=5)

        note = caption("两端 P0、P3 在曲线上，P1、P2 用来控制形状。")
        path = curve()
        self.add(title, note)
        self.play(FadeIn(polygon()), Create(path), run_time=1.15)
        self.clear()
        self.add(title, note, always_redraw(polygon), always_redraw(curve))
        self.wait(2.85)

        self.remove(note)
        note = caption("同一个 t，在每一层线段上取点；最后一个点沿曲线移动。")
        t = ValueTracker(.02)
        def construction():
            first, second, point = casteljau(points(), t.get_value())
            marks = [Line(a,b,color=TEAL,stroke_width=2.5) for a,b in zip(first,first[1:])]
            marks += [Line(*second,color="#966522",stroke_width=3)]
            return VGroup(*marks, *[Dot(q, radius=.075, color=TEAL) for q in first+second], Dot(point, radius=.125, color=RED))
        overlay = always_redraw(construction)
        self.add(note, overlay)
        self.play(t.animate.set_value(.98), run_time=5, rate_func=linear)
        self.wait(1)

        self.remove(note)
        note = caption("把控制点 P1 往下拉：端点不动，曲线的弯法变了。")
        self.add(note)
        self.play(FadeOut(overlay), handle.animate.set_value(.05), run_time=2)
        self.wait(2)
