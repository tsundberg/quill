package examples;

/** Greets people by name. */
public final class Greeter {

    private Greeter() {}

    public static String greetAll(String[] names) {
        StringBuilder greeting = new StringBuilder("Hello");
        for (int i = 0; i < names.length; i++) {
            if (i > 0) {
                greeting.append(" and");
            }
            greeting.append(" ").append(names[i]);
        }
        return greeting.toString();
    }

    public static String braceInString(String name) {
        return "\"{" + name;
    }

    public static String braceInComment(String name) {
        // This } does not end the method.
        /* Neither does this }. */
        return name.trim();
    }
}
