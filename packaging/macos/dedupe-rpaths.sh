#!/bin/sh
# Removes repeated LC_RPATH entries from Mach-O files.
#
# dylibbundler adds its install path as an rpath to every library that
# loads a dependency through @rpath, once per such dependency. dyld refuses
# to load a library with the same rpath twice ("duplicate LC_RPATH").
#
# Usage: dedupe-rpaths.sh file...
set -eu

for f in "$@"; do
	otool -l "$f" | awk '/cmd LC_RPATH/ { getline; getline; print $2 }' | sort | uniq -c |
	while read -r count rpath; do
		# install_name_tool -delete_rpath removes one occurrence per call.
		while [ "$count" -gt 1 ]; do
			install_name_tool -delete_rpath "$rpath" "$f" 2>/dev/null
			count=$((count - 1))
		done
	done
done
