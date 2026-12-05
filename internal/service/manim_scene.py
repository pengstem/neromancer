"""Trusted template. The lesson is read as JSON, never evaluated as code."""
import json
from pathlib import Path

from manim import (
    BLUE_E, DARK_GRAY, DOWN, FadeIn, GOLD_E, LEFT, RIGHT, RoundedRectangle,
    Scene, Square, Text, Transform, UP, VGroup, WHITE,
)


class WorkbenchLesson(Scene):
    def card(self, text, fill):
        box = RoundedRectangle(width=1.0, height=0.74, corner_radius=0.14)
        box.set_stroke(WHITE, opacity=0.65).set_fill(fill, opacity=1)
        return VGroup(box, Text(text, font_size=28).move_to(box))

    def grid(self, frames, n):
        size = min(0.63, 4.0 / n)
        squares = VGroup(*[Square(side_length=size).set_stroke(WHITE, opacity=0.7)
                           for _ in range(n * n)])
        squares.arrange_in_grid(n, n, buff=0.09).move_to(DOWN * 0.38)
        self.add(squares)
        for step, frame in enumerate(frames, 1):
            caption = self.caption(frame, step, len(frames))
            if step == 1:
                current = caption
                self.add(current)
            lit = set(frame.get('on', []))
            color = GOLD_E if frame.get('amber') else BLUE_E
            self.play(Transform(current, caption), *[
                square.animate.set_fill(color if i in lit else DARK_GRAY, opacity=1)
                for i, square in enumerate(squares)
            ], run_time=0.48)
            self.wait(0.68)

    def caption(self, frame, step, total):
        text = Text(f'{step}/{total}  {frame["caption"]}', font_size=30)
        if text.width > 12:
            text.scale_to_fit_width(12)
        return text.move_to(UP * 2.1)

    def sequence(self, frames):
        self.add(Text('已选', font_size=28).move_to(LEFT * 3.6 + UP * 0.6),
                 Text('还在旁边', font_size=28).move_to(LEFT * 3.6 + DOWN * 1.05))
        first = frames[0]
        cards = {item: self.card(item, DARK_GRAY)
                 for item in dict.fromkeys(first.get('path', []) + first.get('left', []))}
        caption = self.caption(first, 1, len(frames))
        self.add(caption)
        for step, frame in enumerate(frames, 1):
            moves = []
            for row, name in enumerate(('path', 'left')):
                for col, item in enumerate(frame.get(name, [])):
                    target = UP * (0.6 - row * 1.65) + RIGHT * (col * 1.25 - 1.5)
                    color = GOLD_E if frame.get('done') and row == 0 else (BLUE_E if row == 0 else DARK_GRAY)
                    if step == 1:
                        cards[item].move_to(target)
                        cards[item][0].set_fill(color, opacity=1)
                        moves.append(FadeIn(cards[item]))
                    else:
                        moves.append(Transform(cards[item], self.card(item, color).move_to(target)))
            if step > 1:
                moves.append(Transform(caption, self.caption(frame, step, len(frames))))
            self.play(*moves, run_time=0.55)
            self.wait(0.72)

    def construct(self):
        data = json.loads(Path(__file__).with_name('lesson.json').read_text(encoding='utf-8'))
        frames = data['frames']
        self.camera.background_color = '#242725'
        title = Text(data['title'], font_size=38)
        if title.width > 12:
            title.scale_to_fit_width(12)
        self.play(FadeIn(title.to_edge(UP, buff=0.55)), run_time=0.4)
        if frames[0].get('grid', 0):
            self.grid(frames, frames[0]['grid'])
        else:
            self.sequence(frames)
        self.wait(0.5)
