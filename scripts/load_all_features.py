#!/usr/bin/env python3
"""
Master feature catalog aggregator for ProMentor Specification Manual.
Merges Chapters 1 to 14 and provides clean access to all 125 features.
"""

import sys
sys.path.append('scripts')

from generate_catalog_part1 import build_full_catalog
from generate_catalog_part2 import get_chapters_7_to_10
from generate_catalog_part3 import get_chapters_11_to_14

def get_complete_manual_chapters():
    ch1_to_6 = build_full_catalog()
    ch7_to_10 = get_chapters_7_to_10()
    ch11_to_14 = get_chapters_11_to_14()
    
    all_chapters = ch1_to_6 + ch7_to_10 + ch11_to_14
    return all_chapters

if __name__ == "__main__":
    chapters = get_complete_manual_chapters()
    print(f"Total Chapters: {len(chapters)}")
    total_features = 0
    for ch in chapters:
        fc = len(ch['features'])
        total_features += fc
        print(f"  Chapter {ch['id']:2d}: {ch['title']} ({fc} features)")
    print(f"Total Features across all chapters: {total_features}")
