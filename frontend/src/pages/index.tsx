import { createSignal, onMount } from 'solid-js';
import {GreetService} from "#/keyv/services";
import {Events} from "@wailsio/runtime";
export default function Home() {
  const [count, setCount] = createSignal(0);
  const [btnText, setBtnText] = createSignal('Hello')
  const [time, setTime] = createSignal('Date.now()')
  const [key, setKey] = createSignal('')

  async function greet() {
    const res = await GreetService.Greet(String(count()))
    setBtnText(res)
  }

  onMount(() => {
    Events.On('time', (t) => {
      setTime(t.data)
    })

    Events.On('system:key-stroke', (k) => {
      setKey(JSON.stringify(k.data, null, 2))
    })
  })

  return (
    <section class="bg-gray-100 text-gray-700 p-8">
      <h1 class="text-2xl font-bold">Home</h1>
      <p class="mt-4">This is the home page.</p>

      <div class="flex items-center space-x-2">
        <button
          type="button"
          class="border rounded-lg px-2 border-gray-900"
          onClick={() => setCount(count() - 1)}
        >
          -
        </button>

        <output class="p-10px">Count: {count()}</output>

        <button
          type="button"
          class="border rounded-lg px-2 border-gray-900"
          onClick={() => setCount(count() + 1)}
        >
          +
        </button>
        <button onClick={greet}>
          {btnText()}
        </button>
        <pre>{key()}</pre>
      </div>
      {time()}
    </section>
  );
}
