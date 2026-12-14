"""Scores images for nudity with NudeNet, entirely on this machine.

Reads one image path per line on stdin and prints one JSON object mapping each path to its
detections: [{"class": "FEMALE_BREAST_EXPOSED", "score": 0.83}, ...].
"""

import json
import sys

from nudenet import NudeDetector


def main() -> None:
    paths = [line.strip() for line in sys.stdin if line.strip()]
    detector = NudeDetector()
    results = {}
    for start in range(0, len(paths), 8):
        batch = paths[start : start + 8]
        try:
            found = detector.detect_batch(batch)
        except Exception:
            found = []
            for path in batch:
                try:
                    found.append(detector.detect(path))
                except Exception:
                    found.append(None)
        for path, detections in zip(batch, found):
            if detections is not None:
                results[path] = [{"class": d["class"], "score": round(d["score"], 3)} for d in detections]
    json.dump(results, sys.stdout)


if __name__ == "__main__":
    main()
