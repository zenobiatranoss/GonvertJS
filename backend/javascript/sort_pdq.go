package javascript

// pdqRuntimeSource is a port of the pattern-defeating quicksort that Go's sort
// and slices packages use. A program that sorts items which compare equal sees
// them in the order that algorithm leaves them in, so reproducing the same
// comparisons and swaps in the same order is what makes the output match go
// run, even though the sort is not stable.
func pdqRuntimeSource() string {
	return `
function go2jsPdqBitsLen(n) {
	let bits = 0;
	while (n > 0) {
		bits++;
		n = Math.floor(n / 2);
	}
	return bits;
}

// go2jsPdqSort sorts n items through less(i, j) and swap(i, j), the two
// operations Go's own sort is written against.
function go2jsPdqSort(n, less, swap) {
	if (n <= 1) {
		return;
	}
	const data = {
		less: (i, j) => Boolean(go2jsCallNow(less, null, [i, j])),
		swap: (i, j) => { go2jsCallNow(swap, null, [i, j]); }
	};
	go2jsPdqLoop(data, 0, n, go2jsPdqBitsLen(n));
}

function go2jsPdqInsertion(data, a, b) {
	for (let i = a + 1; i < b; i++) {
		for (let j = i; j > a && data.less(j, j - 1); j--) {
			data.swap(j, j - 1);
		}
	}
}

function go2jsPdqSiftDown(data, lo, hi, first) {
	let root = lo;
	for (;;) {
		let child = 2 * root + 1;
		if (child >= hi) {
			return;
		}
		if (child + 1 < hi && data.less(first + child, first + child + 1)) {
			child++;
		}
		if (!data.less(first + root, first + child)) {
			return;
		}
		data.swap(first + root, first + child);
		root = child;
	}
}

function go2jsPdqHeap(data, a, b) {
	const first = a;
	const hi = b - a;
	for (let i = Math.floor((hi - 1) / 2); i >= 0; i--) {
		go2jsPdqSiftDown(data, i, hi, first);
	}
	for (let i = hi - 1; i >= 0; i--) {
		data.swap(first, first + i);
		go2jsPdqSiftDown(data, 0, i, first);
	}
}

function go2jsPdqLoop(data, a, b, limit) {
	const maxInsertion = 12;
	let wasBalanced = true;
	let wasPartitioned = true;

	for (;;) {
		const length = b - a;

		if (length <= maxInsertion) {
			go2jsPdqInsertion(data, a, b);
			return;
		}

		if (limit === 0) {
			go2jsPdqHeap(data, a, b);
			return;
		}

		if (!wasBalanced) {
			go2jsPdqBreakPatterns(data, a, b);
			limit--;
		}

		let [pivot, hint] = go2jsPdqChoosePivot(data, a, b);
		// hint: 0 unknown, 1 increasing, 2 decreasing
		if (hint === 2) {
			go2jsPdqReverse(data, a, b);
			pivot = (b - 1) - (pivot - a);
			hint = 1;
		}

		if (wasBalanced && wasPartitioned && hint === 1) {
			if (go2jsPdqPartialInsertion(data, a, b)) {
				return;
			}
		}

		if (a > 0 && !data.less(a - 1, pivot)) {
			a = go2jsPdqPartitionEqual(data, a, b, pivot);
			continue;
		}

		const [mid, already] = go2jsPdqPartition(data, a, b, pivot);
		wasPartitioned = already;

		const leftLen = mid - a;
		const rightLen = b - mid;
		const balanceThreshold = Math.floor(length / 8);

		if (leftLen < rightLen) {
			wasBalanced = leftLen >= balanceThreshold;
			go2jsPdqLoop(data, a, mid, limit);
			a = mid + 1;
		} else {
			wasBalanced = rightLen >= balanceThreshold;
			go2jsPdqLoop(data, mid + 1, b, limit);
			b = mid;
		}
	}
}

function go2jsPdqPartition(data, a, b, pivot) {
	data.swap(a, pivot);
	let i = a + 1;
	let j = b - 1;

	while (i <= j && data.less(i, a)) {
		i++;
	}
	while (i <= j && !data.less(j, a)) {
		j--;
	}
	if (i > j) {
		data.swap(j, a);
		return [j, true];
	}
	data.swap(i, j);
	i++;
	j--;

	for (;;) {
		while (i <= j && data.less(i, a)) {
			i++;
		}
		while (i <= j && !data.less(j, a)) {
			j--;
		}
		if (i > j) {
			break;
		}
		data.swap(i, j);
		i++;
		j--;
	}
	data.swap(j, a);
	return [j, false];
}

function go2jsPdqPartitionEqual(data, a, b, pivot) {
	data.swap(a, pivot);
	let i = a + 1;
	let j = b - 1;

	for (;;) {
		while (i <= j && !data.less(a, i)) {
			i++;
		}
		while (i <= j && data.less(a, j)) {
			j--;
		}
		if (i > j) {
			break;
		}
		data.swap(i, j);
		i++;
		j--;
	}
	return i;
}

function go2jsPdqPartialInsertion(data, a, b) {
	const maxSteps = 5;
	const shortestShifting = 50;
	let i = a + 1;

	for (let step = 0; step < maxSteps; step++) {
		while (i < b && !data.less(i, i - 1)) {
			i++;
		}
		if (i === b) {
			return true;
		}
		if (b - a < shortestShifting) {
			return false;
		}

		data.swap(i, i - 1);

		if (i - a >= 2) {
			for (let j = i - 1; j >= 1; j--) {
				if (!data.less(j, j - 1)) {
					break;
				}
				data.swap(j, j - 1);
			}
		}
		if (b - i >= 2) {
			for (let j = i + 1; j < b; j++) {
				if (!data.less(j, j - 1)) {
					break;
				}
				data.swap(j, j - 1);
			}
		}
	}
	return false;
}

// go2jsPdqBreakPatterns shuffles a few elements with Go's xorshift generator,
// seeded by the length, so that an adversarial input cannot keep the pivot bad.
function go2jsPdqBreakPatterns(data, a, b) {
	const length = b - a;
	if (length < 8) {
		return;
	}
	const mask64 = (1n << 64n) - 1n;
	let state = BigInt(length);
	const modulus = 1n << BigInt(go2jsPdqBitsLen(length));
	const base = a + Math.floor(length / 4) * 2;

	for (let idx = base - 1; idx <= base + 1; idx++) {
		state ^= (state << 13n) & mask64;
		state ^= state >> 7n;
		state ^= (state << 17n) & mask64;
		let other = Number(state & (modulus - 1n));
		if (other >= length) {
			other -= length;
		}
		data.swap(idx, a + other);
	}
}

function go2jsPdqChoosePivot(data, a, b) {
	const shortestNinther = 50;
	const maxSwaps = 4 * 3;
	const l = b - a;
	const counter = { swaps: 0 };
	const quarter = Math.floor(l / 4);
	let i = a + quarter * 1;
	let j = a + quarter * 2;
	let k = a + quarter * 3;

	if (l >= 8) {
		if (l >= shortestNinther) {
			i = go2jsPdqMedian(data, i - 1, i, i + 1, counter);
			j = go2jsPdqMedian(data, j - 1, j, j + 1, counter);
			k = go2jsPdqMedian(data, k - 1, k, k + 1, counter);
		}
		j = go2jsPdqMedian(data, i, j, k, counter);
	}

	if (counter.swaps === 0) {
		return [j, 1];
	}
	if (counter.swaps === maxSwaps) {
		return [j, 2];
	}
	return [j, 0];
}

function go2jsPdqMedian(data, a, b, c, counter) {
	let t;
	if (data.less(b, a)) { counter.swaps++; t = a; a = b; b = t; }
	if (data.less(c, b)) { counter.swaps++; t = b; b = c; c = t; }
	if (data.less(b, a)) { counter.swaps++; t = a; a = b; b = t; }
	return b;
}

function go2jsPdqReverse(data, a, b) {
	let i = a;
	let j = b - 1;
	while (i < j) {
		data.swap(i, j);
		i++;
		j--;
	}
}

// go2jsPdqStable is Go's sort.Stable: insertion sorted blocks merged in place
// with symMerge, which keeps equal items in their original order.
function go2jsPdqStable(n, less, swap) {
	const data = {
		less: (i, j) => Boolean(go2jsCallNow(less, null, [i, j])),
		swap: (i, j) => { go2jsCallNow(swap, null, [i, j]); }
	};
	let blockSize = 20;
	let a = 0;
	let b = blockSize;

	while (b <= n) {
		go2jsPdqInsertion(data, a, b);
		a = b;
		b += blockSize;
	}
	go2jsPdqInsertion(data, a, n);

	while (blockSize < n) {
		a = 0;
		b = 2 * blockSize;
		while (b <= n) {
			go2jsPdqSymMerge(data, a, a + blockSize, b);
			a = b;
			b += 2 * blockSize;
		}
		const m = a + blockSize;
		if (m < n) {
			go2jsPdqSymMerge(data, a, m, n);
		}
		blockSize *= 2;
	}
}

function go2jsPdqSymMerge(data, a, m, b) {
	if (m - a === 1) {
		let i = m;
		let j = b;
		while (i < j) {
			const h = Math.floor((i + j) / 2);
			if (data.less(h, a)) {
				i = h + 1;
			} else {
				j = h;
			}
		}
		for (let k = a; k < i - 1; k++) {
			data.swap(k, k + 1);
		}
		return;
	}

	if (b - m === 1) {
		let i = a;
		let j = m;
		while (i < j) {
			const h = Math.floor((i + j) / 2);
			if (!data.less(m, h)) {
				i = h + 1;
			} else {
				j = h;
			}
		}
		for (let k = m; k > i; k--) {
			data.swap(k, k - 1);
		}
		return;
	}

	const mid = Math.floor((a + b) / 2);
	const n = mid + m;
	let start;
	let r;
	if (m > mid) {
		start = n - b;
		r = mid;
	} else {
		start = a;
		r = m;
	}
	const p = n - 1;

	while (start < r) {
		const c = Math.floor((start + r) / 2);
		if (!data.less(p - c, c)) {
			start = c + 1;
		} else {
			r = c;
		}
	}

	const end = n - start;
	if (start < m && m < end) {
		go2jsPdqRotate(data, start, m, end);
	}
	if (a < start && start < mid) {
		go2jsPdqSymMerge(data, a, start, mid);
	}
	if (mid < end && end < b) {
		go2jsPdqSymMerge(data, mid, end, b);
	}
}

function go2jsPdqSwapRange(data, a, b, n) {
	for (let i = 0; i < n; i++) {
		data.swap(a + i, b + i);
	}
}

function go2jsPdqRotate(data, a, m, b) {
	let i = m - a;
	let j = b - m;

	while (i !== j) {
		if (i > j) {
			go2jsPdqSwapRange(data, m - i, m, j);
			i -= j;
		} else {
			go2jsPdqSwapRange(data, m - i, m + j - i, i);
			j -= i;
		}
	}
	go2jsPdqSwapRange(data, m - i, m, i);
}
`
}
