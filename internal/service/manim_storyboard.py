"""Render a validated storyboard; strings are drawn as plain text, never run."""
import json
from pathlib import Path
from textwrap import wrap

from manim import (
    Arrow, Circle, DOWN, FadeIn, FadeOut, Rectangle, RoundedRectangle,
    Scene, Text, Transform, UP, VGroup, smooth,
)

INK = "#302a24"
PAPER = "#faf7f2"
EMPTY_CELL = "#e8dfd4"
LABEL = "#fffdf7"
UNIT = 0.091


def fitted_text(text, size, color, w, h):
    label = Text(text, font_size=size, color=color)
    if label.width > w:
        label.scale_to_fit_width(w)
    if label.height > h:
        label.scale_to_fit_height(h)
    return label


class WorkbenchLesson(Scene):
    def point(self, x, y):
        return [(x - self.width / 2) * UNIT, (self.height / 2 - y) * UNIT, 0]

    def object_for(self, item):
        kind = item["kind"]
        color = self.palette[item["color"]]
        x, y = item["x"], item["y"]
        center = self.point(x, y)
        if kind == "arrow":
            return Arrow(center, self.point(item["to_x"], item["to_y"]), buff=0,
                         color=color, stroke_width=4, tip_length=0.18)
        w, h = item["w"] * UNIT, item["h"] * UNIT
        if kind == "text":
            return fitted_text(item["text"], 32, color, w, h).move_to(center)
        if kind == "grid":
            rows, cols = item["rows"], item["cols"]
            cw, ch = w / cols, h / rows
            gap = min(cw, ch) * 0.10
            lit = set(item.get("lit", []))
            return VGroup(*[
                Rectangle(width=cw-gap, height=ch-gap, stroke_width=0,
                          fill_color=color if i in lit else EMPTY_CELL, fill_opacity=1)
                .move_to([center[0] - w/2 + (i % cols + 0.5)*cw,
                          center[1] + h/2 - (i // cols + 0.5)*ch, 0])
                for i in range(rows * cols)
            ])
        if kind == "circle":
            shape = Circle(radius=w / 2)
        else:
            shape = RoundedRectangle(width=w, height=h, corner_radius=min(w, h) * 0.12)
        shape.set_stroke(width=0).set_fill(color, opacity=1).move_to(center)
        parts = VGroup(shape)
        if item.get("text"):
            parts.add(fitted_text(item["text"], 29, LABEL, w * 0.76, h * 0.56).move_to(center))
        return parts

    def caption(self, frame, step, total):
        subtitle = f"{step}/{total}  {frame['caption']}"
        return fitted_text("\n".join(wrap(subtitle, width=38)), 29, INK, 12.8, 0.77).to_edge(DOWN, buff=0.28)

    def construct(self):
        data = json.loads(Path(__file__).with_name("lesson.json").read_text(encoding="utf-8"))
        self.width, self.height = data["width"], data["height"]
        self.palette = data["palette"]
        board = data["storyboard"]
        frames = board["frames"]
        self.camera.background_color = PAPER
        self.add(fitted_text(board["title"], 40, INK, 12.8, 0.52).to_edge(UP, buff=0.36))
        objects, previous = {}, {}
        caption = None
        for step, frame in enumerate(frames, 1):
            items = {item["id"]: item for item in frame["items"]}
            moves = [FadeOut(objects.pop(key)) for key in previous if key not in items]
            for level, (key, item) in enumerate(items.items()):
                if key not in objects:
                    objects[key] = self.object_for(item).set_z_index(level)
                    moves.append(FadeIn(objects[key]))
                else:
                    objects[key].set_z_index(level)
                    if item != previous[key]:
                        moves.append(Transform(objects[key], self.object_for(item).set_z_index(level)))
            next_caption = self.caption(frame, step, len(frames)).set_z_index(20)
            if caption is None:
                caption = next_caption
                self.add(caption)
            else:
                moves.append(Transform(caption, next_caption))
            if moves:
                self.play(*moves, run_time=data["transition_ms"] / 1000, rate_func=smooth)
            self.wait(frame["hold_ms"] / 1000)
            previous = items
