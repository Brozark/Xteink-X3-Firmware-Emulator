Akshar | CrossInk 2.1.0 for Xteink X3 and X4

1. Copy fonts/AksharBengali to the SD card so the path is
   /fonts/AksharBengali/AksharBengali_14.cpfont
   Keep the 12 and 16 files alongside it. Merge with existing folders.
2. Copy Books/Bangla-Test.epub to your books folder. Eject and restart.
3. Settings > Reader > Font Options > Font Family > AksharBengali.
   Start at 14 pt. Open the test book. Compare with the same EPUB on
   your phone, especially the first two lines and the bold text.
4. Open an ordinary Unicode Bengali EPUB. If the test works but a book
   does not, check whether it uses legacy font encoding or scanned pages.
   If letters overlap vertically, increase line spacing. If the family
   is missing check for an extra enclosing folder and restart.
5. To undo, switch fonts first and remove only the folders you added.

Other optional families use the same installation steps. Choose the
matching family for each book. Each includes Latin fallback.
Bengali also covers Assamese. Devanagari covers Hindi and Marathi.
Gurmukhi is for Punjabi. Oriya is the file label for Odia.
Gujarati, Kannada, Malayalam, Tamil and Telugu use their script names.
This pack does not add a translated menu or change firmware.

Build notes
CrossInk v2.1.0 commit 1a79aeb
https://github.com/uxjulia/CrossInk/tree/v2.1.0
Used lib/EpdFont/scripts/fontconvert_sdcard.py with Noto Sans script
regular and bold, Noto Sans Latin fallbacks, sizes 12,14,16 and
--intervals bengali,latin-ext,punctuation (or the respective script).
See Noto-License.txt for the source font credits and license.
Host checks use test/ot_shaper/OtShapeCli.cpp and lib/OtShaper.
No physical X3 screen, page cache or memory testing performed.
