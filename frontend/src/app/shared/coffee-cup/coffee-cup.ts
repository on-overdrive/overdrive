import { Component, input } from '@angular/core';

/** A cup of coffee, its steam rising while it is hot. */
@Component({
  selector: 'app-coffee-cup',
  templateUrl: './coffee-cup.html',
  styleUrl: './coffee-cup.css',
})
export class CoffeeCup {
  /** Whether steam rises from the cup. */
  readonly hot = input(false);
  /** Whether the steam rises slowly, to spare the battery. */
  readonly slow = input(false);
  readonly size = input(18);
}
